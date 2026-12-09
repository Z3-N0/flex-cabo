package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Z3-N0/flexlog/v2"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func testLogger() *flexlog.Logger {
	return flexlog.New(flexlog.WithLevel(flexlog.LevelDisabled))
}

func newTestApp(t *testing.T) http.Handler {
	t.Helper()
	h, err := New(testLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return h
}

func do(t *testing.T, h http.Handler, method, target string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHome(t *testing.T) {
	resp := do(t, newTestApp(t), http.MethodGet, "/", nil)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.Code)
	}
	if ct := resp.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cc := resp.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
	if resp.Header().Get("Content-Security-Policy") == "" {
		t.Error("CSP header missing")
	}

	b := resp.Body.String()
	for _, want := range []string{
		`<html lang="en">`,
		"<title>Play Cabo with friends · FlexCabo</title>",
		`<main id="main">`,
		"<h1>Play Cabo with friends</h1>",
	} {
		if !strings.Contains(b, want) {
			t.Errorf("body missing %q\n%s", want, b)
		}
	}
}

func TestHomeUnsupportedLanguageFallsBackToEnglish(t *testing.T) {
	resp := do(t, newTestApp(t), http.MethodGet, "/", map[string]string{"Accept-Language": "fr-FR,fr;q=0.9"})
	if b := resp.Body.String(); !strings.Contains(b, `<html lang="en">`) {
		t.Errorf("want English fallback, got:\n%s", b)
	}
}

func TestRouting(t *testing.T) {
	h := newTestApp(t)
	tests := []struct {
		method, target string
		want           int
	}{
		{http.MethodGet, "/", http.StatusOK},
		{http.MethodHead, "/", http.StatusOK},
		{http.MethodGet, "/nope", http.StatusNotFound},
		{http.MethodPost, "/", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.target, func(t *testing.T) {
			if got := do(t, h, tt.method, tt.target, nil).Code; got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMissingTranslationShowsID(t *testing.T) {
	bundle, err := newBundle()
	if err != nil {
		t.Fatal(err)
	}
	v := view{loc: i18n.NewLocalizer(bundle, "en"), ctx: t.Context(), logger: testLogger()}

	if got := v.T("does.not.exist"); got != "does.not.exist" {
		t.Errorf("T(missing) = %q, want the ID", got)
	}
	if got := v.T("app.name"); got != "FlexCabo" {
		t.Errorf("T(app.name) = %q, want FlexCabo", got)
	}
}

func TestUnknownPageIs500(t *testing.T) {
	bundle, err := newBundle()
	if err != nil {
		t.Fatal(err)
	}
	rd, err := newRenderer(bundle, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	rd.page(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil), "nope", http.StatusOK, nil)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}
