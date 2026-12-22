package handlers

import (
	"testing"
	"time"
)

func TestAttemptsWaitOnlyOnceTheLimitIsReached(t *testing.T) {
	now := time.Date(1843, 9, 4, 0, 0, 0, 0, time.UTC)
	limiter := newAttempts(2, time.Minute, func() time.Time { return now })

	limiter.fail("192.0.2.1")
	if wait := limiter.wait("192.0.2.1"); wait != 0 {
		t.Errorf("after one failure, wait %v, want none", wait)
	}
	now = now.Add(10 * time.Second)
	limiter.fail("192.0.2.1")
	if wait := limiter.wait("192.0.2.1"); wait != 50*time.Second {
		t.Errorf("at the limit, wait %v, want the rest of the window from the first failure, 50s", wait)
	}
	if wait := limiter.wait("198.51.100.7"); wait != 0 {
		t.Errorf("another client waits %v, want none", wait)
	}
	now = now.Add(50 * time.Second)
	if wait := limiter.wait("192.0.2.1"); wait != 0 {
		t.Errorf("once the window passed, wait %v, want none", wait)
	}
	limiter.fail("192.0.2.1")
	if wait := limiter.wait("192.0.2.1"); wait != 0 {
		t.Errorf("a failure in a new window waits %v, want none", wait)
	}
}

func TestAttemptsForgetPassedClientsOnceFull(t *testing.T) {
	now := time.Date(1843, 9, 4, 0, 0, 0, 0, time.UTC)
	limiter := newAttempts(1, time.Minute, func() time.Time { return now })
	for i := range forgetAbove {
		limiter.fail(string(rune(i)))
	}
	now = now.Add(time.Minute)
	limiter.fail("192.0.2.1")
	if len(limiter.failures) != 1 {
		t.Errorf("remembers %d clients, want only the one that failed in the current window", len(limiter.failures))
	}
}

func TestAClientIsItsAddressWithoutThePort(t *testing.T) {
	tests := map[string]string{
		"192.0.2.1:52314":   "192.0.2.1",
		"[2001:db8::1]:443": "2001:db8::1",
		"/run/lum/lum.sock": "/run/lum/lum.sock",
		"":                  "",
	}
	for address, want := range tests {
		if got := clientOf(address); got != want {
			t.Errorf("clientOf(%q) = %q, want %q", address, got, want)
		}
	}
}
