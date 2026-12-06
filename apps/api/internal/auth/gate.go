package auth

import (
	"context"
	"errors"
	"time"
)

// ErrHashBusy reports that every password-hashing slot stayed occupied for the
// whole wait budget. Callers translate it into a 429 rather than queueing
// without bound.
var ErrHashBusy = errors.New("auth: password hashing capacity exhausted")

// hashGateWait is how long a request may wait for a free Argon2id slot. It is
// short on purpose: password verification normally takes tens of milliseconds,
// so waiting longer than a few hash durations means the instance is under
// attack, and shedding load is the correct response.
const hashGateWait = 250 * time.Millisecond

// HashGate bounds concurrent Argon2id computations.
//
// Password hashing is deliberately expensive (RFC 9106 option 2: 64 MiB,
// t=3, p=4). Both login and registration reach it from unauthenticated routes,
// and the per-IP/per-username limiter cannot bound total concurrent hashing
// because usernames are attacker-chosen. Without a hard ceiling a handful of
// requests exhausts memory and CPU, so this gate is the real resource limit.
type HashGate struct {
	slots chan struct{}
}

// NewHashGate builds a gate allowing at most concurrency simultaneous hashes.
// Values below one are raised to one.
func NewHashGate(concurrency int) *HashGate {
	if concurrency < 1 {
		concurrency = 1
	}
	return &HashGate{slots: make(chan struct{}, concurrency)}
}

// Concurrency reports the configured slot count.
func (g *HashGate) Concurrency() int {
	if g == nil {
		return 0
	}
	return cap(g.slots)
}

// Acquire reserves one slot and returns its release function. The returned
// release is never nil when err is nil and is safe to call exactly once.
//
// A nil gate accepts everything, which keeps hand-built test services working;
// production always installs a configured gate.
func (g *HashGate) Acquire(ctx context.Context, wait time.Duration) (func(), error) {
	if g == nil {
		return func() {}, nil
	}
	if wait <= 0 {
		wait = hashGateWait
	}
	// Fast path: capacity is available right now.
	select {
	case g.slots <- struct{}{}:
		return func() { <-g.slots }, nil
	default:
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case g.slots <- struct{}{}:
		return func() { <-g.slots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, ErrHashBusy
	}
}
