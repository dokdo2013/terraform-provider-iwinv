package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/dokdo2013/terraform-provider-iwinv/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
)

const (
	// taintRecovery follows a create whose service exists but was not verified.
	// Terraform taints such a resource and proposes destroying it next.
	taintRecovery = " The ID is saved in state, but Terraform marks this resource as tainted and the next plan proposes destroying it. Inspect the service in the iwinv console first. If it is healthy, run `terraform untaint` with this resource's address and plan again; do not apply the replacement."
	// unknownCreate follows a failed create call, which may still have succeeded.
	unknownCreate = " No create retry was performed. If an ID was returned it is saved in state. Otherwise the service may still exist without being tracked: look for its name in the iwinv console before applying again."
	// missingIdentity follows a successful list without a never-verified ID.
	missingIdentity = " The ID stays in state because creation may be delayed. Check the iwinv console. If the service definitely does not exist, run `terraform state rm` with this resource's address before planning again."
)

// retryableRead reports failures where repeating a read is safe and useful.
// Contract violations and other rejections still fail immediately.
func retryableRead(err error) bool {
	var e *client.Error
	if !errors.As(err, &e) {
		return false
	}
	switch e.Kind {
	case "transport", "response_read", "invalid_json":
		return true
	case "http_status":
		return e.Status == http.StatusTooManyRequests || e.Status >= http.StatusInternalServerError || e.Code == "LIMIT_EXCEEDED"
	case "business_error":
		return e.Code == "LIMIT_EXCEEDED"
	}
	return false
}

// pollRead repeats a read until done accepts the row or the operation timeout
// ends. A brief outage must not fail a completed write: after create, that
// failure taints a healthy service. This helper never repeats a write.
func pollRead[T any](ctx context.Context, interval time.Duration, read func(context.Context) (*T, error), done func(*T) (bool, error)) (*T, error) {
	var last error
	expired := func(err error) error {
		if last == nil {
			return err
		}
		return fmt.Errorf("%w; the last read failed: %w", err, last)
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, expired(err)
		}
		row, err := read(ctx)
		if err == nil {
			last = nil
			ok, err := done(row)
			if err != nil {
				return nil, err
			}
			if ok {
				return row, nil
			}
		} else if ctx.Err() != nil {
			return nil, expired(ctx.Err())
		} else if !retryableRead(err) {
			return nil, err
		} else {
			last = err
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, expired(ctx.Err())
		case <-timer.C:
		}
	}
}

// recordsHistory reports that configuration supplies a create-only value which
// state never had. Read cannot return it, so import leaves it null.
func recordsHistory(prior, plan attr.Value) bool {
	return prior.IsNull() && !plan.IsNull() && !plan.IsUnknown()
}
