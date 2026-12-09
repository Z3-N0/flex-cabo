package middleware

import "net/http"

// csp allows only our own origin. No inline scripts or styles, so no nonce is
// needed. connect-src 'self' also covers same-origin WebSockets.
const csp = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; " +
	"connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// SecurityHeaders sets headers that are the same on every response.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Robots-Tag", "noindex") // trycloudflare URLs get indexed otherwise
		next.ServeHTTP(w, r)
	})
}
