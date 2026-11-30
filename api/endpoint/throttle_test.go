package endpoint_test

import (
	"context"
	"errors"
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/progresshans/godj/api/endpoint"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/web"
)

func TestAccountThrottleUsesAdmittedPrincipalAndOwnsRetryHeader(t *testing.T) {
	var calls int
	wait := 1500 * time.Millisecond
	var cause error
	check := func(ctx context.Context, actor auth.Principal) (time.Duration, error) {
		if ctx.Err() != nil || actor.ID() != "actor" {
			t.Fatal("quota received a different request identity")
		}
		calls++
		return wait, cause
	}
	config := baseConfig(t)
	config.Admission = endpoint.All(view).Throttled(check)
	prepared, err := endpoint.New(bearer(t, view), config)
	if err != nil {
		t.Fatal(err)
	}
	var observed error
	app := application(t, prepared, func(_ web.Response, err error) { observed = err })
	if rec := send(app, "GET", "/api/typed/", "", false); rec.Code != 401 || calls != 0 {
		t.Fatal("unauthenticated request charged", rec.Code, calls)
	}
	for _, row := range []struct {
		delay  time.Duration
		header string
	}{{1500 * time.Millisecond, "2"}, {1, "1"}, {time.Duration(math.MaxInt64), "9223372037"}} {
		wait = row.delay
		rec := send(app, "GET", "/api/typed/", "", true)
		if rec.Code != http.StatusTooManyRequests || rec.Body.String() != `{"code":"throttled","errors":[]}` ||
			rec.Header().Get("Retry-After") != row.header || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(rec.Code, rec.Header(), rec.Body.String())
		}
	}
	wait = 0
	if rec := send(app, "GET", "/api/typed/", "", true); rec.Code != 200 || rec.Header().Get("Retry-After") != "" {
		t.Fatal("admitted request", rec.Code, rec.Header())
	}
	cause = errors.New("unavailable quota store")
	if rec := send(app, "GET", "/api/typed/", "", true); rec.Code != 500 || !errors.Is(observed, cause) || rec.Header().Get("Retry-After") != "" {
		t.Fatal("quota store failure", rec.Code, observed)
	}
	wait, cause = -time.Second, nil
	if rec := send(app, "GET", "/api/typed/", "", true); rec.Code != 500 {
		t.Fatal("negative quota duration admitted input", rec.Code)
	}
	withoutGrant, err := endpoint.New(bearer(t, change), config)
	if err != nil {
		t.Fatal(err)
	}
	before := calls
	if rec := send(application(t, withoutGrant, nil), "GET", "/api/typed/", "", true); rec.Code != 403 || calls != before {
		t.Fatal("permission denial charged quota", rec.Code, calls)
	}
	for _, admission := range []endpoint.Admission{endpoint.CSRFOnly(false).Throttled(check), endpoint.Authenticated().Throttled(nil), config.Admission.Throttled(check)} {
		config.Admission = admission
		if _, err := endpoint.New(bearer(t, view), config); err == nil {
			t.Fatal("accepted ambiguous or anonymous account throttle")
		}
	}
	config.Admission = endpoint.All(view).Throttled(check)
	config.Errors = []endpoint.Status{{Code: 429, Description: "another owner"}}
	if _, err := endpoint.New(bearer(t, view), config); err == nil {
		t.Fatal("application could return 429 without the declared retry header")
	}
}
