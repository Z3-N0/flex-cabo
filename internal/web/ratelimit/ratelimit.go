// Package ratelimit limits attempts per client IP with one token bucket each.
package ratelimit

import (
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

// sweepInterval is how often Allow deletes idle IPs.
const sweepInterval = 10 * time.Minute

// Limiter allows each IP burst attempts, then one per every.
type Limiter struct {
	mu        sync.Mutex
	visitors  map[string]*visitor // pointer: rate.Limiter must not be copied
	every     time.Duration
	burst     int
	idle      time.Duration // forget an IP after this long
	lastSweep time.Time
}

type visitor struct {
	lim      *rate.Limiter
	lastSeen time.Time
}

// New returns a Limiter. every and burst must be positive.
func New(every time.Duration, burst int) (*Limiter, error) {
	const op = "ratelimit.New"

	if every <= 0 {
		return nil, apperr.New(op, errcode.ERateLimitInvalid, "every must be positive, got "+every.String(), nil)
	}
	if burst < 1 {
		return nil, apperr.New(op, errcode.ERateLimitInvalid, "burst must be at least 1", nil)
	}

	return &Limiter{
		visitors: make(map[string]*visitor),
		every:    every,
		burst:    burst,
		// Refill time of an empty bucket; forgetting sooner grants a free refill.
		idle: every * time.Duration(burst),
	}, nil
}

// Allow reports whether ip may attempt at now, else how long to wait.
func (l *Limiter) Allow(ip string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastSweep) >= sweepInterval {
		l.sweep(now)
		l.lastSweep = now
	}

	v, ok := l.visitors[ip]
	if !ok {
		v = &visitor{lim: rate.NewLimiter(rate.Every(l.every), l.burst)}
		l.visitors[ip] = v
	}
	v.lastSeen = now

	// Cancel a refused reservation so it doesn't extend the wait.
	r := v.lim.ReserveN(now, 1)
	if d := r.DelayFrom(now); d > 0 {
		r.CancelAt(now)
		return false, d
	}
	return true, 0
}

// sweep deletes idle IPs. Caller holds l.mu.
func (l *Limiter) sweep(now time.Time) {
	for ip, v := range l.visitors {
		if now.Sub(v.lastSeen) > l.idle {
			delete(l.visitors, ip)
		}
	}
}
