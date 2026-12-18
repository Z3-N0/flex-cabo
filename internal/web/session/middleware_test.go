package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// serve runs Load around a handler that records the session it saw.
func serve(t *testing.T, m *Manager, cookie *http.Cookie) (*httptest.ResponseRecorder, Session, bool) {
	t.Helper()
	var (
		got Session
		ok  bool
	)
	h := m.Load(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got, ok = FromContext(r.Context())
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec, got, ok
}

func responseCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == CookieName {
			return c
		}
	}
	return nil
}

func TestLoadNoCookie(t *testing.T) {
	m := NewManager(time.Hour)
	rec, _, ok := serve(t, m, nil)

	if ok {
		t.Fatal("guest request has a session")
	}
	if responseCookie(t, rec) != nil {
		t.Fatal("guest got a session cookie")
	}
	if len(m.sessions) != 0 {
		t.Fatal("guest request created a session")
	}
}

func TestLoadValidCookie(t *testing.T) {
	m := NewManager(time.Hour)
	s := m.Create(7, "name")

	rec, got, ok := serve(t, m, &http.Cookie{Name: CookieName, Value: s.ID})
	if !ok || got.UserID != 7 {
		t.Fatalf("FromContext = %+v, %v", got, ok)
	}

	c := responseCookie(t, rec)
	if c == nil {
		t.Fatal("cookie was not refreshed")
	}
	if c.Value != s.ID || c.MaxAge != 3600 || c.Path != "/" ||
		!c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Domain != "" {
		t.Errorf("cookie = %+v", c)
	}
}

func TestLoadUnknownCookie(t *testing.T) {
	m := NewManager(time.Hour)
	rec, _, ok := serve(t, m, &http.Cookie{Name: CookieName, Value: "forged"})

	if ok {
		t.Fatal("unknown session ID was accepted")
	}
	c := responseCookie(t, rec)
	if c == nil || c.MaxAge >= 0 {
		t.Fatalf("cookie not cleared: %+v", c)
	}
	if len(m.sessions) != 0 {
		t.Fatal("unknown cookie created a session")
	}
}
