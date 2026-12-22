package handlers

import (
	"net"
	"sync"
	"time"
)

// attempts counts the failures of each client within a window, so a secret
// such as an invitation's cannot be guessed by trying. Behind a reverse proxy
// every client shares the proxy's address, and so shares one count.
type attempts struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	now      func() time.Time
	failures map[string]failures
}

type failures struct {
	count int
	since time.Time
}

// forgetAbove bounds how many clients are remembered before the ones whose
// window has passed are dropped.
const forgetAbove = 10_000

func newAttempts(limit int, window time.Duration, now func() time.Time) *attempts {
	return &attempts{
		limit:    limit,
		window:   window,
		now:      now,
		failures: make(map[string]failures),
	}
}

// wait says how long client must wait before trying again: zero while it is
// under the limit.
func (a *attempts) wait(client string) time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	counted, found := a.failures[client]
	if !found {
		return 0
	}
	elapsed := a.now().Sub(counted.since)
	if elapsed >= a.window {
		delete(a.failures, client)
		return 0
	}
	if counted.count < a.limit {
		return 0
	}
	return a.window - elapsed
}

func (a *attempts) fail(client string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	if len(a.failures) >= forgetAbove {
		a.forgetPassed(now)
	}
	counted := a.failures[client]
	if counted.count == 0 || now.Sub(counted.since) >= a.window {
		counted = failures{since: now}
	}
	counted.count++
	a.failures[client] = counted
}

func (a *attempts) forgetPassed(now time.Time) {
	for client, counted := range a.failures {
		if now.Sub(counted.since) >= a.window {
			delete(a.failures, client)
		}
	}
}

// clientOf names a client by its address without the port, which changes
// with every connection.
func clientOf(remoteAddress string) string {
	host, _, err := net.SplitHostPort(remoteAddress)
	if err != nil {
		return remoteAddress
	}
	return host
}
