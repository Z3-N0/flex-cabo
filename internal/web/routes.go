package web

import "net/http"

// registerRoutes is the single place where all routes are defined.
func registerRoutes(mux *http.ServeMux) {
	// Pages and /assets/ are added with the templates.
	_ = mux
}
