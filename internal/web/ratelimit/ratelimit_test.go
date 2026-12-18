package ratelimit

import (
	"testing"
	"time"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

var t0 = time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

func mustNew(t *testing.T, every time.Duration, burst int) *Limiter {
	t.Helper()
	l, err := New(every, burst)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return l
}

func TestNewRejectsInvalidLimits(t *testing.T) {
	tests := []struct {
		name  string
		every time.Duration
		burst int
	}{
		{"zero every", 0, 3},
		{"negative every", -time.Second, 3},
		{"zero burst", time.Second, 0},
		{"negative burst", time.Second, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, err := New(tt.every, tt.burst)
			if l != nil || !apperr.IsKind(err, errcode.ERateLimitInvalid) {
				t.Fatalf("New(%v, %d) = %v, %v; want nil, ERateLimitInvalid", tt.every, tt.burst, l, err)
			}
		})
	}
}

func TestBurstThenOnePerInterval(t *testing.T) {
	l := mustNew(t, 20*time.Minute, 3)

	for i := range 3 {
		if ok, _ := l.Allow("a", t0); !ok {
			t.Fatalf("attempt %d refused, want burst of 3", i+1)
		}
	}
	ok, wait := l.Allow("a", t0)
	if ok || wait != 20*time.Minute {
		t.Fatalf("4th attempt = %v, %v; want refused, 20m", ok, wait)
	}

	// Refusals must not extend the wait.
	for range 5 {
		l.Allow("a", t0.Add(10*time.Minute))
	}
	if ok, wait := l.Allow("a", t0.Add(15*time.Minute)); ok || wait != 5*time.Minute {
		t.Fatalf("at +15m = %v, %v; want refused, 5m", ok, wait)
	}

	if ok, _ := l.Allow("a", t0.Add(20*time.Minute)); !ok {
		t.Fatal("at +20m refused, want one new attempt")
	}
	if ok, _ := l.Allow("a", t0.Add(20*time.Minute)); ok {
		t.Fatal("second attempt at +20m allowed, want only one")
	}
}

func TestIPsHaveSeparateLimits(t *testing.T) {
	l := mustNew(t, time.Minute, 1)

	if ok, _ := l.Allow("a", t0); !ok {
		t.Fatal("a refused")
	}
	if ok, _ := l.Allow("a", t0); ok {
		t.Fatal("a allowed twice")
	}
	if ok, _ := l.Allow("b", t0); !ok {
		t.Fatal("b refused because of a")
	}
}

func TestSweepForgetsOnlyRefilledIPs(t *testing.T) {
	l := mustNew(t, 20*time.Minute, 3) // idle = 60m

	for range 3 {
		l.Allow("a", t0)
	}

	// Sweep at +10m keeps a, and a stays blocked.
	l.Allow("b", t0.Add(sweepInterval))
	if _, ok := l.visitors["a"]; !ok {
		t.Fatal("a forgotten after 10m, want kept until its bucket is full (60m)")
	}
	if ok, _ := l.Allow("a", t0.Add(sweepInterval)); ok {
		t.Fatal("a allowed at +10m, want still blocked")
	}

	l.Allow("b", t0.Add(sweepInterval+61*time.Minute))
	if _, ok := l.visitors["a"]; ok {
		t.Fatal("a still stored after 60m idle, want forgotten")
	}
	if n := len(l.visitors); n != 1 {
		t.Fatalf("%d visitors stored, want 1 (b)", n)
	}
}
