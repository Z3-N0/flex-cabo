package web

import "net/http"

// routes is the single place where all routes are defined.
// "GET" patterns also allow HEAD; other methods get 405.
func (a *app) routes(mux *http.ServeMux) {
	load := a.sessions.Load

	// Public.
	// {$} matches exactly "/"; plain "/" would match every path.
	mux.Handle("GET /{$}", load(http.HandlerFunc(a.home)))
	// Trailing slash: everything under /assets/. No session needed.
	mux.Handle("GET /assets/", a.assets)

	// Guests only: logged-in users are sent to the lobby.
	guest := func(h http.HandlerFunc) http.Handler { return load(a.guestOnly(h)) }
	mux.Handle("GET /login", guest(a.loginPage))
	// Only POSTs are limited, after guestOnly.
	mux.Handle("POST /login", guest(a.limited(a.loginLimit, "login", a.login)))
	mux.Handle("GET /register", guest(a.registerPage))
	mux.Handle("POST /register", guest(a.limited(a.registerLimit, "register", a.register)))

	// Logged in only: guests are sent to /login.
	user := func(h http.HandlerFunc) http.Handler { return load(a.requireUser(h)) }
	mux.Handle("GET /lobby", user(a.lobby))
	mux.Handle("POST /logout", user(a.logout))
}
