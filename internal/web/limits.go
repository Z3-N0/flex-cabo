package web

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/Z3-N0/flex-cabo/internal/web/middleware"
	"github.com/Z3-N0/flex-cabo/internal/web/ratelimit"
)

// Per-IP limits. Register is stricter: signup is open.
const (
	loginEvery    = 12 * time.Second // 5 per minute
	loginBurst    = 5
	registerEvery = 20 * time.Minute // 3 per hour
	registerBurst = 3
)

// limited runs h while the client IP is under l's limit, else renders page with 429.
func (a *app) limited(l *ratelimit.Limiter, page string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := middleware.ClientIP(r)
		ok, wait := l.Allow(ip, time.Now())
		if ok {
			h(w, r)
			return
		}

		// Round up so it's never "0". Set before page() writes the header.
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		a.logger.Warn(r.Context(), "rate limited", "ip", ip, "page", page, "retryAfter", wait.String())

		var form authForm
		form.fail("form", "form.tooManyAttempts")
		a.views.page(w, r, page, http.StatusTooManyRequests, form)
	}
}
