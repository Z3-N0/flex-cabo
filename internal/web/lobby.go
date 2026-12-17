package web

import "net/http"

// lobby is the logged-in start page. Rooms are added with the game.
func (a *app) lobby(w http.ResponseWriter, r *http.Request) {
	a.views.page(w, r, "lobby", http.StatusOK, nil)
}
