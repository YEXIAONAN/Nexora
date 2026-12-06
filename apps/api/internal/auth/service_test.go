package auth

import (
	"context"
	"testing"
	"time"
)

// These helpers sit between HTTP handlers and the Argon2id gate, so they must be
// exercised without a database: a bug here breaks every login and every
// password change while the pure hashing tests still pass.
func TestServiceHashHelpersRoundTrip(t *testing.T) {
	svc := &Service{gate: NewHashGate(2)}
	ctx := context.Background()
	const password = "correct horse battery staple"

	hash, err := svc.hashPassword(ctx, password)
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	if hash == "" || hash == password {
		t.Fatalf("hashPassword returned an unusable value %q", hash)
	}

	ok, err := svc.verifyPassword(ctx, hash, password)
	if err != nil {
		t.Fatalf("verifyPassword: %v", err)
	}
	if !ok {
		t.Fatal("verifyPassword rejected the correct password")
	}

	ok, err = svc.verifyPassword(ctx, hash, "wrong password")
	if err != nil {
		t.Fatalf("verifyPassword wrong: %v", err)
	}
	if ok {
		t.Fatal("verifyPassword accepted a wrong password")
	}
}

func TestServiceHashHelpersReportSaturation(t *testing.T) {
	svc := &Service{gate: NewHashGate(1)}
	ctx := context.Background()

	release, err := svc.gate.Acquire(ctx, time.Second)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	defer release()

	// The only hashing slot is held, so the helper must shed load instead of
	// blocking indefinitely.
	if _, err := svc.hashPassword(ctx, "correct horse battery staple"); err == nil {
		t.Fatal("hashPassword succeeded while the gate was saturated")
	}
}

func TestServiceHashHelpersWorkWithoutAGate(t *testing.T) {
	// Hand-built services in other tests omit the gate; hashing must still work.
	svc := &Service{}
	hash, err := svc.hashPassword(context.Background(), "correct horse battery staple")
	if err != nil {
		t.Fatalf("hashPassword without gate: %v", err)
	}
	ok, err := svc.verifyPassword(context.Background(), hash, "correct horse battery staple")
	if err != nil || !ok {
		t.Fatalf("verifyPassword without gate: ok=%v err=%v", ok, err)
	}
}
