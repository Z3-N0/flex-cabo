package web

import (
	"bytes"
	"context"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/Z3-N0/flexlog/v2"
	"github.com/google/safehtml/template"
	"github.com/nicksnyder/go-i18n/v2/i18n"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/web/session"
)

const (
	baseTemplate = "ui/templates/base.html"
	pagesGlob    = "ui/templates/pages/*.html"
)

// renderer holds one parsed template set per page (base + that page)
type renderer struct {
	pages  map[string]*template.Template
	bundle *i18n.Bundle
	logger *flexlog.Logger
}

func newRenderer(bundle *i18n.Bundle, logger *flexlog.Logger) (*renderer, error) {
	const op = "web.newRenderer"

	tfs := template.TrustedFSFromEmbed(files)
	paths, err := fs.Glob(files, pagesGlob)
	if err != nil {
		return nil, apperr.New(op, errcode.EWebInitFailed, "list pages", err)
	}

	rd := &renderer{pages: make(map[string]*template.Template, len(paths)), bundle: bundle, logger: logger}
	for _, p := range paths {
		// path, not path/filepath: embed paths always use "/".
		name := strings.TrimSuffix(path.Base(p), ".html")
		t, err := template.New(name).ParseFS(tfs, baseTemplate, p)
		if err != nil {
			return nil, apperr.New(op, errcode.EWebInitFailed, "parse page "+name, err)
		}
		rd.pages[name] = t
	}
	return rd, nil
}

type view struct {
	Lang     string
	UserName string // "" for guests
	Data     any

	loc    *i18n.Localizer
	ctx    context.Context
	logger *flexlog.Logger
}

func (v view) T(id string) string {
	s, err := v.loc.Localize(&i18n.LocalizeConfig{MessageID: id})
	if err != nil {
		v.logger.Warn(v.ctx, "missing translation", "id", id, "err", err.Error())
		return id
	}
	return s
}

// page renders the page name with the given status. A request made by htmx
// gets only the "fragment" template (title + content, swapped into #main);
// anything else (first load, refresh, shared link, history restore) gets the
// whole page. That's what lets every SPA URL also work directly.
func (rd *renderer) page(w http.ResponseWriter, r *http.Request, name string, status int, data any) {
	ctx := r.Context()

	t, ok := rd.pages[name]
	if !ok {
		rd.logger.Error(ctx, "unknown page", "page", name)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	loc := i18n.NewLocalizer(rd.bundle, r.Header.Get("Accept-Language"))
	// The language actually used (after fallback), not the one requested.
	_, tag, _ := loc.LocalizeWithTag(&i18n.LocalizeConfig{MessageID: "app.name"})

	v := view{Lang: tag.String(), Data: data, loc: loc, ctx: ctx, logger: rd.logger}
	if s, ok := session.FromContext(ctx); ok {
		v.UserName = s.UserName
	}

	tmpl := "base"
	if isHTMX(r) && r.Header.Get("HX-History-Restore-Request") != "true" {
		tmpl = "fragment"
	}

	// Render into a buffer first: a template error then never sends half a page with a 200.
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, tmpl, v); err != nil {
		rd.logger.Error(ctx, "render page", "page", name, "err", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store") // HTML can contain user data and is tiny
	h.Set("Vary", "HX-Request")        // same URL, two different bodies
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// isHTMX reports whether htmx sent the request.
func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

// redirect sends the browser to url with a FULL page load. For htmx requests
// that's the HX-Redirect header (a 3xx would be followed by fetch and its body
// swapped into #main, header and all); for normal requests a 303 See Other, so
// a POST is followed by a GET.
func redirect(w http.ResponseWriter, r *http.Request, url string) {
	if isHTMX(r) {
		w.Header().Set("HX-Redirect", url)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
}

// serverError logs err and answers 500 without details.
func (a *app) serverError(w http.ResponseWriter, r *http.Request, err error) {
	a.logger.Error(r.Context(), "request failed", "err", err.Error())
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
