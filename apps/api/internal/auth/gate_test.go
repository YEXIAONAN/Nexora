package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestHashGateLimitsConcurrency(t *testing.T) {
	gate := NewHashGate(1)
	release, err := gate.Acquire(context.Background(), time.Second)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}

	// The only slot is taken: a short wait must shed load instead of queueing.
	if _, err := gate.Acquire(context.Background(), 20*time.Millisecond); !errors.Is(err, ErrHashBusy) {
		t.Fatalf("second acquire err = %v, want ErrHashBusy", err)
	}

	release()

	// Releasing must return the slot to the pool.
	releaseAgain, err := gate.Acquire(context.Background(), time.Second)
	if err != nil {
		t.Fatalf("acquire after release: %v", err)
	}
	releaseAgain()
}

func TestHashGateHonoursContextCancellation(t *testing.T) {
	gate := NewHashGate(1)
	release, err := gate.Acquire(context.Background(), time.Second)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	defer release()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := gate.Acquire(ctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("acquire err = %v, want context.Canceled", err)
	}
}

func TestHashGateNilGateNeverBlocks(t *testing.T) {
	var gate *HashGate
	release, err := gate.Acquire(context.Background(), time.Nanosecond)
	if err != nil {
		t.Fatalf("nil gate acquire: %v", err)
	}
	release()
	if got := gate.Concurrency(); got != 0 {
		t.Fatalf("nil gate concurrency = %d, want 0", got)
	}
}

func TestNewHashGateClampsConcurrency(t *testing.T) {
	if got := NewHashGate(0).Concurrency(); got != 1 {
		t.Fatalf("concurrency = %d, want 1", got)
	}
	if got := NewHashGate(-3).Concurrency(); got != 1 {
		t.Fatalf("concurrency = %d, want 1", got)
	}
	if got := NewHashGate(6).Concurrency(); got != 6 {
		t.Fatalf("concurrency = %d, want 6", got)
	}
}
