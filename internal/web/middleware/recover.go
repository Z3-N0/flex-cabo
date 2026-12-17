package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/Z3-N0/flexlog/v2"
)

// Recover turns a panic in a handler into a logged 500 instead of a dropped connection.
func Recover(logger *flexlog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				// net/http panics with ErrAbortHandler on purpose to abort a
				// response; it must reach net/http.
				if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(v)
				}
				logger.Error(r.Context(), "panic recovered",
					"panic", fmt.Sprint(v),
					"stack", string(debug.Stack()),
				)
				// Never send the panic value to the client.
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}()
			next.ServeHTTP(w, r)
		})
	}
}
