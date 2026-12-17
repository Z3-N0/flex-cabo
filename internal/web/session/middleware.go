package session

import (
	"context"
	"net/http"
)

// CookieName is the name of the session cookie.
const CookieName = "session"

// ctxKey is unexported, so no other package can read or overwrite the value.
type ctxKey struct{}

// Load puts the request's session (if any) into the request context and
// refreshes the cookie, so its lifetime slides together with the session.
// A cookie for an unknown or expired session is cleared. Requests without a
// valid session pass through as guests: use FromContext to check.
func (m *Manager) Load(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(CookieName)
		if err != nil { // no cookie: guest
			next.ServeHTTP(w, r)
			return
		}

		s, ok := m.Get(c.Value)
		if !ok {
			ClearCookie(w)
			next.ServeHTTP(w, r)
			return
		}

		m.SetCookie(w, s)
		ctx := context.WithValue(r.Context(), ctxKey{}, s)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// FromContext returns the session that Load found for this request.
func FromContext(ctx context.Context) (Session, bool) {
	s, ok := ctx.Value(ctxKey{}).(Session)
	return s, ok
}

// SetCookie writes the session cookie. Secure is always on: browsers accept
// Secure cookies on http://localhost, and Cloudflare serves the app over HTTPS.
func (m *Manager) SetCookie(w http.ResponseWriter, s Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    s.ID,
		Path:     "/",
		MaxAge:   int(m.ttl.Seconds()),
		HttpOnly: true, // JavaScript can't read it, so XSS can't steal it
		Secure:   true,
		SameSite: http.SameSiteLaxMode, // not sent on cross-site POSTs
	})
}

// ClearCookie tells the browser to delete the session cookie.
func ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}
