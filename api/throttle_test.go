package api_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/auth"
)

func quotaPrincipal(t *testing.T, id string) auth.Principal {
	t.Helper()
	actor, err := auth.NewPrincipal(auth.PrincipalConfig{ID: id, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	return actor
}

func TestAccountThrottleExpiresPerIdentityAndBoundsStorage(t *testing.T) {
	now := time.Unix(1_000, 0)
	config := api.AccountThrottleConfig{Requests: 2, Period: time.Minute, MaxEntries: 3, Clock: func() time.Time { return now }}
	admit, err := api.NewAccountThrottle(config)
	if err != nil {
		t.Fatal(err)
	}
	check := func(actor auth.Principal, delay time.Duration, want error) {
		t.Helper()
		got, err := admit(t.Context(), actor)
		if got != delay || !errors.Is(err, want) {
			t.Fatalf("wait %v, error %v; want %v, %v", got, err, delay, want)
		}
	}
	first, second := quotaPrincipal(t, "first"), quotaPrincipal(t, "second")
	check(first, 0, nil)
	now = now.Add(250 * time.Millisecond)
	check(first, 0, nil)
	check(second, 0, nil)
	check(first, time.Minute-250*time.Millisecond, nil)
	check(second, 0, api.ErrThrottleCapacity)
	now = now.Add(-time.Second)
	check(first, time.Minute-250*time.Millisecond, nil)
	now = time.Unix(1_060, 0)
	check(second, 0, nil)
	check(second, 250*time.Millisecond, nil)
	now = now.Add(250 * time.Millisecond)
	check(first, 0, nil)
	check(second, 0, nil)
	now = now.Add(time.Minute)
	check(quotaPrincipal(t, "new"), 0, nil)
	check(first, 0, nil)
	check(second, 0, nil)
}

func TestAccountThrottleAtomicallyChargesAuthenticatedDomain(t *testing.T) {
	const limit = 7
	now := time.Unix(100, 0)
	admit, err := api.NewAccountThrottle(api.AccountThrottleConfig{
		Requests: limit, Period: time.Minute, MaxEntries: limit + 2, Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	actor := quotaPrincipal(t, "same-id")
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if wait, err := admit(canceled, actor); !errors.Is(err, context.Canceled) || wait != 0 {
		t.Fatal("canceled admission", wait, err)
	}
	if _, err := admit(t.Context(), auth.Anonymous()); err == nil {
		t.Fatal("accepted an anonymous account")
	}
	var accepted, denied atomic.Int64
	var group sync.WaitGroup
	start := make(chan struct{})
	for range 64 {
		group.Go(func() {
			<-start
			delay, err := admit(t.Context(), actor)
			switch {
			case err != nil:
				t.Errorf("admit: %v", err)
			case delay == 0:
				accepted.Add(1)
			case delay == time.Minute:
				denied.Add(1)
			default:
				t.Errorf("wrong retry delay %v", delay)
			}
		})
	}
	close(start)
	group.Wait()
	if accepted.Load() != limit || denied.Load() != 64-limit {
		t.Fatalf("accepted %d, denied %d", accepted.Load(), denied.Load())
	}
	for _, digit := range []string{"1", "2"} {
		domain, err := auth.NewCredentialDomain(strings.Repeat(digit, 64))
		if err != nil {
			t.Fatal(err)
		}
		credential, err := auth.NewCredentialForDomain(domain, "reader", "fixture", actor)
		if err != nil {
			t.Fatal(err)
		}
		if wait, err := admit(t.Context(), credential.Principal()); err != nil || wait != 0 {
			t.Fatal("distinct credential domain shared a charge", wait, err)
		}
	}
	for _, invalid := range []api.AccountThrottleConfig{{}, {Requests: 2, Period: 1, MaxEntries: 1}, {Requests: 1, MaxEntries: 1}} {
		if _, err := api.NewAccountThrottle(invalid); err == nil {
			t.Fatal("accepted invalid quota")
		}
	}
}
