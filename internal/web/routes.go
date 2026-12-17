package web

import "net/http"

// routes is the single place where all routes are defined.
func (a *app) routes(mux *http.ServeMux) {
	// {$} matches exactly "/"; plain "/" would match every path.
	// "GET" also allows HEAD; other methods get 405.
	mux.Handle("GET /{$}", a.sessions.Load(http.HandlerFunc(a.home)))
	// Trailing slash: matches everything under /assets/.
	mux.Handle("GET /assets/", a.assets)
}
