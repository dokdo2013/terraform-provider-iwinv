package provider

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dokdo2013/terraform-provider-iwinv/internal/client"
)

func TestRetryableRead(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{&client.Error{Kind: "transport"}, true},
		{&client.Error{Kind: "response_read", Status: 200}, true},
		{&client.Error{Kind: "invalid_json", Status: 200}, true},
		{&client.Error{Kind: "http_status", Status: 500}, true},
		{&client.Error{Kind: "http_status", Status: 429}, true},
		{&client.Error{Kind: "http_status", Status: 400, Code: "LIMIT_EXCEEDED"}, true},
		{&client.Error{Kind: "http_status", Status: 401}, false},
		{&client.Error{Kind: "http_status", Status: 404, Code: "NOT_FOUND"}, false},
		{&client.Error{Kind: "business_error", Status: 200}, false},
		{errors.New("contract violation"), false},
	} {
		if retryableRead(tc.err) != tc.want {
			t.Errorf("%v: retryable != %v", tc.err, tc.want)
		}
	}
}

func TestPollReadStopsAndExplains(t *testing.T) {
	outage := &client.Error{Kind: "http_status", Status: 503}
	never := func(*int) (bool, error) { return false, nil }
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := pollRead(ctx, time.Millisecond, func(context.Context) (*int, error) { return nil, outage }, never)
	if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, outage) || !strings.Contains(err.Error(), "HTTP 503") {
		t.Fatal("timeout hides the outage:", err)
	}
	reads := 0
	rejected := &client.Error{Kind: "http_status", Status: 403}
	_, err = pollRead(context.Background(), time.Millisecond, func(context.Context) (*int, error) { reads++; return nil, rejected }, never)
	if !errors.Is(err, rejected) || reads != 1 {
		t.Fatal("rejected read was repeated", reads, err)
	}
}
