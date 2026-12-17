package web

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

// assets serves the embedded files under /assets/.
func assets() (http.Handler, error) {
	const op = "web.assets"

	sub, err := fs.Sub(files, "ui/assets")
	if err != nil {
		return nil, apperr.New(op, errcode.EWebInitFailed, "open embedded assets", err)
	}
	fileServer := http.FileServerFS(sub)

	return http.StripPrefix("/assets/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// FileServer would show a directory listing for folders.
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		// Embedded files have no modification time, so without this browsers
		// and Cloudflare could keep serving old CSS after a release.
		w.Header().Set("Cache-Control", "no-cache")
		fileServer.ServeHTTP(w, r)
	})), nil
}
