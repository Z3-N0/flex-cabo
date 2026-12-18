package web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Z3-N0/flex-cabo/internal/auth"
	"github.com/Z3-N0/flex-cabo/internal/store"
	"github.com/Z3-N0/flex-cabo/internal/web/session"
)

const goodPassword = "correct horse battery"

// browser is a client with a cookie jar against an HTTPS test server
// (the session cookie is Secure, so plain HTTP would never send it back).
type browser struct {
	t      *testing.T
	base   string
	client *http.Client
	ip     string // sent as CF-Connecting-IP if set
}

func newBrowser(t *testing.T, st *store.Store) *browser {
	t.Helper()
	h, err := New(testLogger(), session.NewManager(time.Hour), st)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)

	jar, _ := cookiejar.New(nil)
	c := srv.Client()
	c.Jar = jar
	// Don't follow redirects: the tests check where they point.
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &browser{t: t, base: srv.URL, client: c}
}

// do sends a request and returns status, Location (or HX-Redirect) and body.
func (b *browser) do(method, path string, form url.Values, htmx bool) (int, string, string) {
	b.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(b.t.Context(), method, b.base+path, body)
	if err != nil {
		b.t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if htmx {
		req.Header.Set("HX-Request", "true")
	}
	if b.ip != "" {
		req.Header.Set("CF-Connecting-IP", b.ip)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	loc := resp.Header.Get("Location")
	if hx := resp.Header.Get("HX-Redirect"); hx != "" {
		loc = hx
	}
	return resp.StatusCode, loc, string(raw)
}

func creds(name, pw string) url.Values {
	return url.Values{"name": {name}, "password": {pw}}
}

func TestAuthFlow(t *testing.T) {
	b := newBrowser(t, testStore(t))

	// Guest: lobby is closed.
	if code, loc, _ := b.do("GET", "/lobby", nil, false); code != http.StatusSeeOther || loc != "/login" {
		t.Fatalf("guest /lobby = %d %q, want 303 /login", code, loc)
	}

	// Anyone can sign up.
	if code, loc, _ := b.do("POST", "/register", creds("Pramesh", goodPassword), false); code != http.StatusSeeOther || loc != "/lobby" {
		t.Fatalf("register = %d %q, want 303 /lobby", code, loc)
	}

	// Logged in: lobby greets by name; / and /login send to the lobby.
	code, _, body := b.do("GET", "/lobby", nil, false)
	if code != http.StatusOK || !strings.Contains(body, "Welcome, Pramesh") {
		t.Fatalf("/lobby = %d, body:\n%s", code, body)
	}
	for _, p := range []string{"/", "/login", "/register"} {
		if code, loc, _ := b.do("GET", p, nil, false); code != http.StatusSeeOther || loc != "/lobby" {
			t.Errorf("logged-in GET %s = %d %q, want 303 /lobby", p, code, loc)
		}
	}

	// Logout ends the session.
	if code, loc, _ := b.do("POST", "/logout", url.Values{}, false); code != http.StatusSeeOther || loc != "/" {
		t.Fatalf("logout = %d %q, want 303 /", code, loc)
	}
	if code, _, _ := b.do("GET", "/lobby", nil, false); code != http.StatusSeeOther {
		t.Fatalf("/lobby after logout = %d, want 303", code)
	}

	// Log back in, name case doesn't matter.
	if code, loc, _ := b.do("POST", "/login", creds("pramesh", goodPassword), false); code != http.StatusSeeOther || loc != "/lobby" {
		t.Fatalf("login = %d %q, want 303 /lobby", code, loc)
	}
}

func TestLoginFailuresLookTheSame(t *testing.T) {
	st := testStore(t)
	if _, err := st.CreateUser(t.Context(), "alice", auth.Hash(goodPassword)); err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t, st)

	_, _, wrongPw := b.do("POST", "/login", creds("alice", "not the password"), true)
	code, _, unknown := b.do("POST", "/login", creds("nobody", goodPassword), true)

	if code != http.StatusUnprocessableEntity {
		t.Fatalf("failed login = %d, want 422", code)
	}
	if !strings.Contains(unknown, "Wrong name or password.") {
		t.Fatalf("missing error message:\n%s", unknown)
	}
	// The pages differ only in the echoed name.
	if strings.ReplaceAll(wrongPw, `value="alice"`, "") != strings.ReplaceAll(unknown, `value="nobody"`, "") {
		t.Fatal("wrong password and unknown user give different responses")
	}
}

func TestRegisterValidation(t *testing.T) {
	st := testStore(t)
	b := newBrowser(t, st)

	tests := []struct {
		name, user, pw, wantMsg string
	}{
		{"name too short", "ab", goodPassword, "Use 3–20 characters"},
		{"name with space", "a b c", goodPassword, "Use 3–20 characters"},
		{"name too long", strings.Repeat("a", 21), goodPassword, "Use 3–20 characters"},
		{"password too short", "alice", "elevenchars", "at least 12"},
		{"password too long", "alice", strings.Repeat("x", 129), "at most 128"},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// One IP per case to stay under the register limit.
			b.ip = fmt.Sprintf("203.0.113.%d", i+1)
			code, _, body := b.do("POST", "/register", creds(tt.user, tt.pw), true)
			if code != http.StatusUnprocessableEntity || !strings.Contains(body, tt.wantMsg) {
				t.Fatalf("= %d, want 422 with %q:\n%s", code, tt.wantMsg, body)
			}
			if strings.Contains(body, tt.pw) && len(tt.pw) > 5 {
				t.Fatal("password echoed back into the page")
			}
		})
	}

	// 12 characters, any kind, is enough.
	b.ip = "203.0.113.100"
	if code, _, _ := b.do("POST", "/register", creds("alice", "twelve chars"), false); code != http.StatusSeeOther {
		t.Fatalf("12-char password rejected: %d", code)
	}
}

func TestRegisterIsOpenAndNamesAreUnique(t *testing.T) {
	st := testStore(t)
	if _, err := st.CreateUser(t.Context(), "first", auth.Hash(goodPassword)); err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t, st)

	// Anyone with the URL can sign up.
	if code, loc, _ := b.do("POST", "/register", creds("second", goodPassword), false); code != http.StatusSeeOther || loc != "/lobby" {
		t.Fatalf("second user register = %d %q, want 303 /lobby", code, loc)
	}

	// A taken name (any case) is a form error, not a crash.
	b2 := newBrowser(t, st)
	code, _, body := b2.do("POST", "/register", creds("FIRST", goodPassword), true)
	if code != http.StatusUnprocessableEntity || !strings.Contains(body, "already taken") {
		t.Fatalf("taken name = %d, want 422 with message:\n%s", code, body)
	}
}

func TestHTMXGetsFragmentAndHXRedirect(t *testing.T) {
	b := newBrowser(t, testStore(t))

	// Fragment: no <html>, no header, but a <title> htmx can use.
	code, _, body := b.do("GET", "/login", nil, true)
	if code != http.StatusOK || strings.Contains(body, "<html") || strings.Contains(body, "<header") {
		t.Fatalf("htmx GET /login is not a fragment:\n%s", body)
	}
	if !strings.Contains(body, "<title>Log in · FlexCabo</title>") {
		t.Fatalf("fragment has no title:\n%s", body)
	}

	// History restore (back button with cache off) needs the full page.
	req, _ := http.NewRequestWithContext(t.Context(), "GET", b.base+"/login", nil)
	req.Header.Set("HX-Request", "true")
	req.Header.Set("HX-History-Restore-Request", "true")
	resp, err := b.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	full, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(full), "<html") {
		t.Fatal("history restore did not get the full page")
	}
	if v := resp.Header.Get("Vary"); v != "HX-Request" {
		t.Errorf("Vary = %q, want HX-Request", v)
	}

	// htmx redirects use HX-Redirect (full page load), not a 3xx.
	code, loc, _ := b.do("GET", "/lobby", nil, true)
	if code != http.StatusNoContent || loc != "/login" {
		t.Fatalf("htmx guest /lobby = %d %q, want 204 + HX-Redirect /login", code, loc)
	}
}

func TestLogoutIsPostOnly(t *testing.T) {
	b := newBrowser(t, testStore(t))
	if code, _, _ := b.do("GET", "/logout", nil, false); code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /logout = %d, want 405", code)
	}
}

func TestAuthIsRateLimitedPerIP(t *testing.T) {
	tests := []struct {
		path       string
		allowed    int
		retryAfter string
		form       func(i int) url.Values
	}{
		{"/login", loginBurst, "12", func(int) url.Values { return creds("nobody", goodPassword) }},
		{"/register", registerBurst, "1200", func(i int) url.Values { return creds(fmt.Sprintf("user%d", i), "short") }},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			b := newBrowser(t, testStore(t))
			b.ip = "203.0.113.1"

			for i := range tt.allowed {
				if code, _, _ := b.do("POST", tt.path, tt.form(i), true); code != http.StatusUnprocessableEntity {
					t.Fatalf("attempt %d = %d, want 422 (not limited yet)", i+1, code)
				}
			}

			req, err := http.NewRequestWithContext(t.Context(), "POST", b.base+tt.path, strings.NewReader(tt.form(99).Encode()))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			req.Header.Set("CF-Connecting-IP", b.ip)
			resp, err := b.client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			raw, _ := io.ReadAll(resp.Body)

			if resp.StatusCode != http.StatusTooManyRequests {
				t.Fatalf("over limit = %d, want 429", resp.StatusCode)
			}
			if got := resp.Header.Get("Retry-After"); got != tt.retryAfter {
				t.Fatalf("Retry-After = %q, want %q", got, tt.retryAfter)
			}
			if !strings.Contains(string(raw), "Too many attempts") {
				t.Fatalf("message missing:\n%s", raw)
			}

			b.ip = "203.0.113.2"
			if code, _, _ := b.do("POST", tt.path, tt.form(100), true); code != http.StatusUnprocessableEntity {
				t.Fatalf("other IP = %d, want 422", code)
			}
		})
	}
}

func TestLoginPageIsNotRateLimited(t *testing.T) {
	b := newBrowser(t, testStore(t))
	b.ip = "203.0.113.1"
	for i := range loginBurst + 3 {
		if code, _, _ := b.do("GET", "/login", nil, false); code != http.StatusOK {
			t.Fatalf("GET %d = %d, want 200", i+1, code)
		}
	}
}
