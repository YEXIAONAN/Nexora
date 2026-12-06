package auth

import (
	"sync"
	"time"
)

// LoginLimiter counts recent attempts per key with a sliding window. Login
// keys on client IP + username; registration keys on client IP alone because
// every attempt costs a full Argon2id hash. It is per-process, which matches the
// single-instance deployment of ADR 0001; a multi-replica deployment would need
// shared state.
type LoginLimiter struct {
	mu       sync.Mutex
	failures map[string][]time.Time
	max      int
	window   time.Duration
	now      func() time.Time
}

func NewLoginLimiter(max int, window time.Duration) *LoginLimiter {
	return &LoginLimiter{
		failures: make(map[string][]time.Time),
		max:      max,
		window:   window,
		now:      time.Now,
	}
}

// Allow reports whether another attempt may proceed.
func (l *LoginLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.prune(key)) < l.max
}

// RecordFailure registers a failed login attempt.
func (l *LoginLimiter) RecordFailure(key string) { l.Record(key) }

// Record registers one attempt under key regardless of its outcome.
// Registration reuses the counter because a successful sign-up is as expensive
// as a failed login, so both must consume budget.
func (l *LoginLimiter) Record(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.failures[key] = append(l.prune(key), l.now())
	if len(l.failures) > 4096 {
		l.sweep()
	}
}

// Reset clears the counter after a successful login.
func (l *LoginLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}

// prune drops entries older than the window; caller holds the mutex.
func (l *LoginLimiter) prune(key string) []time.Time {
	cutoff := l.now().Add(-l.window)
	kept := l.failures[key][:0]
	for _, at := range l.failures[key] {
		if at.After(cutoff) {
			kept = append(kept, at)
		}
	}
	if len(kept) == 0 {
		delete(l.failures, key)
		return nil
	}
	l.failures[key] = kept
	return kept
}

func (l *LoginLimiter) sweep() {
	for key := range l.failures {
		l.prune(key)
	}
}
