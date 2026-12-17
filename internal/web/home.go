package web

import "net/http"

// serves the landing page
func (a *app) home(w http.ResponseWriter, r *http.Request) {
	a.views.page(w, r, "home", http.StatusOK, nil)
}
