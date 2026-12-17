package web

import (
	"net/http"

	"github.com/Z3-N0/flex-cabo/internal/web/session"
)

// requireUser lets only logged-in users through; guests go to /login.
func (a *app) requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := session.FromContext(r.Context()); !ok {
			redirect(w, r, "/login")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// guestOnly sends logged-in users to the lobby (no point showing them /login).
func (a *app) guestOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := session.FromContext(r.Context()); ok {
			redirect(w, r, "/lobby")
			return
		}
		next.ServeHTTP(w, r)
	})
}
