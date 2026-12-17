package web

import (
	"net/http"

	"github.com/Z3-N0/flex-cabo/internal/web/session"
)

// home is the landing page for guests; logged-in users go straight to the lobby.
func (a *app) home(w http.ResponseWriter, r *http.Request) {
	if _, ok := session.FromContext(r.Context()); ok {
		redirect(w, r, "/lobby")
		return
	}
	a.views.page(w, r, "home", http.StatusOK, nil)
}
