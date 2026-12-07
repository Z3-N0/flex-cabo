package middleware

import (
	"crypto/rand"
	"net/http"

	"github.com/Z3-N0/flexlog/v2"
)

// RequestID gives every request a random ID, attaches it to the context
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := rand.Text()
		w.Header().Set("X-Request-ID", id)
		ctx := flexlog.WithTraceID(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
