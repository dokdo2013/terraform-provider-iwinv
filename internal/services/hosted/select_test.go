package hosted

import (
	"context"
	"testing"
)

// Another service in an unsupported state must not block management of a valid
// one, but it still prevents concluding that a different service is gone.
func TestReadIgnoresUnrelatedMalformedRow(t *testing.T) {
	for name, tc := range map[string]struct {
		row  string
		read func(DBMSAPI, string) (bool, error)
	}{
		"dbms": {dbmsRow, func(a DBMSAPI, id string) (bool, error) {
			r, err := (&DBMSService{API: a}).Read(context.Background(), id)
			return r != nil, err
		}},
		"cache": {cacheRow, func(a DBMSAPI, id string) (bool, error) {
			r, err := (&CacheService{API: a}).Read(context.Background(), id)
			return r != nil, err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			f := &dbmsFake{hostingFake{reply: envelope("[" + `{"service_idx":7,"status":"unknown"},` + tc.row + "]")}}
			if found, err := tc.read(f, "9007199254740993"); err != nil || !found {
				t.Fatal("unrelated row blocked a valid service", err)
			}
			if found, err := tc.read(f, "12"); err == nil || found {
				t.Fatal("unverified list proved absence")
			}
		})
	}
}
