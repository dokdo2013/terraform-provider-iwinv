package provider

import (
	"context"
	"errors"
	"net/url"
	"os"
	"regexp"
	"sync"
	"testing"

	"github.com/dokdo2013/terraform-provider-iwinv/internal/client"
	"github.com/dokdo2013/terraform-provider-iwinv/internal/services/compute"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// These tests cover paths where Terraform would delete a healthy service: a
// failed read-back after a successful create taints the resource, and an import
// lacks creation history. All fixtures are synthetic.

// flaky fails the first reads after a write, like a brief API outage.
type flaky struct {
	mu    sync.Mutex
	armed bool
	fails int
	err   error
}

func (f *flaky) arm() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.armed = true
}
func (f *flaky) hit() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.armed || f.fails == 0 {
		return nil
	}
	f.fails--
	return f.err
}

type flakyDB struct {
	*dbAPI
	f *flaky
}

func (a flakyDB) Get(ctx context.Context, p string, q url.Values) (client.Envelope, error) {
	if err := a.f.hit(); err != nil {
		return client.Envelope{}, err
	}
	return a.dbAPI.Get(ctx, p, q)
}
func (a flakyDB) PostJSON(ctx context.Context, p string, b any) (client.Envelope, error) {
	a.f.arm()
	return a.dbAPI.PostJSON(ctx, p, b)
}

type flakyStorage struct {
	*storageAPI
	f *flaky
}

func (a flakyStorage) Get(ctx context.Context, p string, q url.Values) (client.Envelope, error) {
	if err := a.f.hit(); err != nil {
		return client.Envelope{}, err
	}
	return a.storageAPI.Get(ctx, p, q)
}
func (a flakyStorage) PostJSON(ctx context.Context, p string, b any) (client.Envelope, error) {
	a.f.arm()
	return a.storageAPI.PostJSON(ctx, p, b)
}

type flakyHosting struct {
	*hostingAPI
	f *flaky
}

func (a flakyHosting) Get(ctx context.Context, p string, q url.Values) (client.Envelope, error) {
	if err := a.f.hit(); err != nil {
		return client.Envelope{}, err
	}
	return a.hostingAPI.Get(ctx, p, q)
}
func (a flakyHosting) PostJSON(ctx context.Context, p string, b any) (client.Envelope, error) {
	a.f.arm()
	return a.hostingAPI.PostJSON(ctx, p, b)
}

type flakyCache struct {
	*contentCacheAPI
	f *flaky
}

func (a flakyCache) Get(ctx context.Context, p string, q url.Values) (client.Envelope, error) {
	if err := a.f.hit(); err != nil {
		return client.Envelope{}, err
	}
	return a.contentCacheAPI.Get(ctx, p, q)
}
func (a flakyCache) PostJSON(ctx context.Context, p string, b any) (client.Envelope, error) {
	a.f.arm()
	return a.contentCacheAPI.PostJSON(ctx, p, b)
}

type flakyGroup struct {
	*groupAPI
	f *flaky
}

func (a flakyGroup) Get(ctx context.Context, p string, q url.Values) (client.Envelope, error) {
	if err := a.f.hit(); err != nil {
		return client.Envelope{}, err
	}
	return a.groupAPI.Get(ctx, p, q)
}
func (a flakyGroup) PostJSON(ctx context.Context, p string, b any) (client.Envelope, error) {
	a.f.arm()
	return a.groupAPI.PostJSON(ctx, p, b)
}

func protocolOnly(t *testing.T) {
	t.Helper()
	if os.Getenv("IWINV_PROTOCOL_TEST") != "1" {
		t.Skip("set IWINV_PROTOCOL_TEST=1")
	}
}

func TestProtocolCreateSurvivesTransientReadFailures(t *testing.T) {
	protocolOnly(t)
	t.Setenv("TF_VAR_hosting_ftp", hostingFTPSecret)
	t.Setenv("TF_VAR_hosting_db", hostingDBSecret)
	t.Setenv("TF_VAR_cache_ftp", cacheFTPSecret)
	for _, outage := range []error{
		&client.Error{Kind: "transport"},
		&client.Error{Kind: "http_status", Status: 502},
		&client.Error{Kind: "http_status", Status: 429},
	} {
		type fixture struct {
			name, address, config string
			api                   compute.API
			creates               func() int
		}
		f := &flaky{fails: 2, err: outage}
		db, nas, web, cache, group := newDBAPI(), newStorageAPI(), newHostingAPI(), newContentCacheAPI(), newGroupAPI()
		for _, tc := range []fixture{
			{"dbms", "iwinv_db_instance.test", dbConfig("tfexamplea", `["192.0.2.1"]`, ""), flakyDB{db, f}, func() int { return db.creates }},
			{"nas", "iwinv_shared_storage.test", storageConfig("tfexamplea", `{"192.0.2.1" = "RO"}`, ""), flakyStorage{nas, f}, func() int { return nas.creates }},
			{"webhosting", "iwinv_webhosting.test", hostingConfig("tfexamplea", "", true), flakyHosting{web, f}, func() int { return web.creates }},
			{"cache", "iwinv_content_cache.test", cacheConfig("tfexamplea", `["a.example.invalid"]`, "", true), flakyCache{cache, f}, func() int { return cache.creates }},
			{"group", "iwinv_security_group.test", groupConfig("tf-synthetic", "Synthetic group", false), flakyGroup{group, f}, func() int { return group.creates }},
		} {
			t.Run(tc.name+"/"+outage.Error(), func(t *testing.T) {
				f.mu.Lock()
				f.armed, f.fails = false, 2
				f.mu.Unlock()
				resource.Test(t, resource.TestCase{IsUnitTest: true, ProtoV6ProviderFactories: groupFactories(tc.api), Steps: []resource.TestStep{
					{Config: tc.config, Check: resource.TestCheckResourceAttrSet(tc.address, "id")},
					{Config: tc.config, PlanOnly: true, ExpectNonEmptyPlan: false},
				}})
				if tc.creates() != 1 {
					t.Fatalf("creates = %d, want exactly one", tc.creates())
				}
			})
		}
	}
}

// Recording creation history on an imported service must never plan deletion.
func TestProtocolImportedHistoryIsRecordedWithoutReplacement(t *testing.T) {
	protocolOnly(t)
	db, nas := newDBAPI(), newStorageAPI()
	seed := map[string]any{"product_id": "synthetic_redis", "name": "tf-dbms-basic", "id": "tfexamplea", "allowip": []string{"192.0.2.1"}}
	if _, err := db.PostJSON(context.Background(), "/v1/dbms", seed); err != nil {
		t.Fatal(err)
	}
	if _, err := nas.PostJSON(context.Background(), "/v1/apinas", nasSeed()); err != nil {
		t.Fatal(err)
	}
	const id = "9007199254740993"
	for _, tc := range []struct {
		name, address, attribute, without, with, changed, message string
		api                                                       compute.API
		deletes                                                   func() int
	}{
		{"dbms", "iwinv_db_instance.test", "account_name", dbConfig("", `["192.0.2.1"]`, ""), dbConfig("tfexamplea", `["192.0.2.1"]`, ""), dbConfig("tfexamplea", `["192.0.2.1"]`, `description = "changed"`), "Record the DBMS account history first", db, func() int { return db.deletes }},
		{"nas", "iwinv_shared_storage.test", "share_name", storageConfig("", `{"192.0.2.1" = "RO"}`, ""), storageConfig("tfexamplea", `{"192.0.2.1" = "RO"}`, ""), storageConfig("tfexamplea", `{"192.0.2.1" = "RO"}`, `description = "changed"`), "Record the NAS share name history first", nas, func() int { return nas.deletes }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{IsUnitTest: true, ProtoV6ProviderFactories: groupFactories(tc.api), Steps: []resource.TestStep{
				{Config: tc.without, ResourceName: tc.address, ImportState: true, ImportStateId: id, ImportStatePersist: true},
				{Config: tc.without, PlanOnly: true, ExpectNonEmptyPlan: false},
				// A mismatched creation setting plus a historical name must not
				// become an approved-looking destroy/create plan.
				{Config: tc.changed, ExpectError: regexp.MustCompile(tc.message)},
				{Config: tc.with, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(tc.address, plancheck.ResourceActionUpdate)}},
					Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(tc.address, "id", id), resource.TestCheckResourceAttr(tc.address, tc.attribute, "tfexamplea"), func(*terraform.State) error {
						if tc.deletes() != 0 {
							return errors.New("recording history deleted the service")
						}
						return nil
					})},
				{Config: tc.with, PlanOnly: true, ExpectNonEmptyPlan: false},
			}})
		})
	}
}

func nasSeed() map[string]any {
	return map[string]any{"product_id": "synthetic_nas", "name": "tf-nas-basic", "sharename": "tfexamplea", "hdd": int64(100), "allowip": map[string]string{"192.0.2.1": "RO"}}
}

func TestProtocolRuleImportRejectsOppositeDirection(t *testing.T) {
	protocolOnly(t)
	a := newRuleAPI()
	config := ruleConfig("first", "", "tcp", 443, 443, "192.0.2.0/24")
	ruleIDs := map[string]string{}
	resource.Test(t, resource.TestCase{IsUnitTest: true, ProtoV6ProviderFactories: groupFactories(a), Steps: []resource.TestStep{
		{Config: config, Check: func(s *terraform.State) error {
			for _, name := range []string{"iwinv_security_group_ingress_rule.test", "iwinv_security_group_egress_rule.peer"} {
				ruleIDs[name] = s.RootModule().Resources[name].Primary.ID
			}
			return nil
		}},
		{Config: config, ResourceName: "iwinv_security_group_ingress_rule.test", ImportState: true, ImportStateIdFunc: func(*terraform.State) (string, error) {
			return ruleIDs["iwinv_security_group_egress_rule.peer"], nil
		}, ExpectError: regexp.MustCompile("Security rule direction mismatch")},
	}})
}
