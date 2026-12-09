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
)

const (
	baseTemplate = "ui/templates/base.html"
	pagesGlob    = "ui/templates/pages/*.html"
)

// renderer holds one parsed template set per page (base + that page), so
// each page can define its own "title" and "content" blocks.
type renderer struct {
	pages  map[string]*template.Template // "home" -> base.html + fragments/home.html
	bundle *i18n.Bundle
	logger *flexlog.Logger
}

// newRenderer parses every page at startup, so a broken template stops the
// app instead of turning into a 500 later.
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

// view is "." inside every template.
type view struct {
	Lang string
	Data any // page-specific data, nil for home

	loc    *i18n.Localizer
	ctx    context.Context // lives for one request only
	logger *flexlog.Logger
}

// T returns the translated message. A missing ID is logged and the ID itself
// is shown, so a typo is visible on the page instead of crashing it.
func (v view) T(id string) string {
	s, err := v.loc.Localize(&i18n.LocalizeConfig{MessageID: id})
	if err != nil {
		v.logger.Warn(v.ctx, "missing translation", "id", id, "err", err.Error())
		return id
	}
	return s
}

// page renders the full page name with the given status.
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

	// Render into a buffer first: a template error then never sends half a page with a 200.
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", v); err != nil {
		rd.logger.Error(ctx, "render page", "page", name, "err", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store") // HTML can contain user data and is tiny
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}
