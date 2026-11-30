package api

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/progresshans/godj/auth"
)

// AccountThrottle atomically admits one request by an authenticated principal.
// Zero admits it. A positive duration rejects it and gives the time to retry.
// A store error aborts admission. Share the same function on every route and
// authentication profile that charges the same quota.
type AccountThrottle func(context.Context, auth.Principal) (time.Duration, error)

// AccountThrottleConfig defines one process-local sliding window. MaxEntries
// bounds all retained admissions across accounts. Clock defaults to time.Now.
type AccountThrottleConfig struct {
	Requests   int
	Period     time.Duration
	MaxEntries int
	Clock      func() time.Time
}

// ErrThrottleCapacity means that the bounded store cannot track another
// admission without discarding one that is still active.
var ErrThrottleCapacity = errors.New("api throttle: active admission capacity reached")

// NewAccountThrottle creates one quota shared by its callers. Each credential
// domain has a separate identity space. Unbound principals share the identity
// space of this instance. Distributed applications can supply an AccountThrottle
// backed by an atomic shared store instead.
func NewAccountThrottle(config AccountThrottleConfig) (AccountThrottle, error) {
	if config.Requests < 1 || config.Period <= 0 || config.MaxEntries < config.Requests {
		return nil, &Error{Code: FailureInvalidConfig, Field: "account_throttle", Detail: "positive requests and period and sufficient admission capacity are required"}
	}
	if config.Clock == nil {
		config.Clock = time.Now
	}
	window := &accountWindow{config: config, accounts: make(map[throttleIdentity]*accountHistory)}
	return window.admit, nil
}

type throttleIdentity struct {
	domain auth.CredentialDomain
	id     string
}

type accountHistory struct {
	key         throttleIdentity
	first, last *admissionTime
	count       int
}

// Admissions are ordered once across the whole scope and once per account.
// Expiry removes only the oldest entries, including accounts never seen again.
type admissionTime struct {
	until       time.Time
	account     *accountHistory
	next        *admissionTime
	nextAccount *admissionTime
}

type accountWindow struct {
	mu          sync.Mutex
	config      AccountThrottleConfig
	accounts    map[throttleIdentity]*accountHistory
	first, last *admissionTime
	observed    time.Time
	entries     int
}

func (w *accountWindow) admit(ctx context.Context, principal auth.Principal) (time.Duration, error) {
	if ctx == nil || !principal.Authenticated() {
		return 0, &Error{Code: FailureInvalidRequest, Field: "account_throttle", Detail: "a context and an authenticated principal are required"}
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	domain, _ := principal.CredentialDomain()
	key := throttleIdentity{domain: domain, id: principal.ID()}
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.config.Clock()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if now.Before(w.observed) {
		now = w.observed
	}
	w.observed = now
	w.expire(now)
	account := w.accounts[key]
	if account != nil && account.count >= w.config.Requests {
		return account.first.until.Sub(now), nil
	}
	if w.entries == w.config.MaxEntries {
		return 0, ErrThrottleCapacity
	}
	if account == nil {
		account = &accountHistory{key: key}
		w.accounts[key] = account
	}
	event := &admissionTime{until: now.Add(w.config.Period), account: account}
	if w.last == nil {
		w.first = event
	} else {
		w.last.next = event
	}
	w.last = event
	if account.last == nil {
		account.first = event
	} else {
		account.last.nextAccount = event
	}
	account.last = event
	account.count++
	w.entries++
	return 0, nil
}

func (w *accountWindow) expire(now time.Time) {
	for w.first != nil && !w.first.until.After(now) {
		event := w.first
		w.first = event.next
		account := event.account
		account.first = event.nextAccount
		account.count--
		if account.first == nil {
			delete(w.accounts, account.key)
		}
		w.entries--
	}
	if w.first == nil {
		w.last = nil
	}
}
