package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Z3-N0/flexlog/v2"
)

func testLogger() *flexlog.Logger {
	return flexlog.New(flexlog.WithSink(flexlog.NewWriterSink(io.Discard)))
}

func newReq(t *testing.T) *http.Request {
	t.Helper()
	return httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
}

func TestChainOrder(t *testing.T) {
	var got []string
	mw := func(name string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = append(got, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		got = append(got, "handler")
	}), mw("A"), mw("B"))

	h.ServeHTTP(httptest.NewRecorder(), newReq(t))

	if strings.Join(got, ",") != "A,B,handler" {
		t.Fatalf("order = %v, want A,B,handler", got)
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		cfHeader   string
		want       string
	}{
		{"direct client", "203.0.113.5:4000", "", "203.0.113.5"},
		{"direct client spoofing header", "203.0.113.5:4000", "1.2.3.4", "203.0.113.5"},
		{"via cloudflared", "127.0.0.1:5000", "198.51.100.7", "198.51.100.7"},
		{"via cloudflared, ipv6 loopback", "[::1]:5000", "2001:db8::1", "2001:db8::1"},
		{"loopback without header", "127.0.0.1:5000", "", "127.0.0.1"},
		{"loopback with garbage header", "127.0.0.1:5000", "evil\nlog line", "127.0.0.1"},
		{"remoteAddr without port", "weird", "", "weird"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newReq(t)
			r.RemoteAddr = tt.remoteAddr
			if tt.cfHeader != "" {
				r.Header.Set("CF-Connecting-IP", tt.cfHeader)
			}
			if got := ClientIP(r); got != tt.want {
				t.Errorf("ClientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRequestID(t *testing.T) {
	var ctxID string
	h := RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		ctxID = flexlog.TraceIDFromContext(r.Context())
	}))

	req := newReq(t)
	req.Header.Set("X-Request-ID", "client-chosen")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	headerID := rec.Header().Get("X-Request-ID")
	if headerID == "" || headerID == "client-chosen" {
		t.Fatalf("X-Request-ID = %q, want a fresh server-generated ID", headerID)
	}
	if ctxID != headerID {
		t.Fatalf("context trace ID = %q, header = %q, want equal", ctxID, headerID)
	}

	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, newReq(t))
	if rec2.Header().Get("X-Request-ID") == headerID {
		t.Fatal("two requests got the same ID")
	}
}

func TestSecurityHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	SecurityHeaders(http.NotFoundHandler()).ServeHTTP(rec, newReq(t))

	for k, want := range map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "same-origin",
		"X-Frame-Options":         "DENY",
		"Permissions-Policy":      "camera=(), microphone=(), geolocation=()",
		"Content-Security-Policy": csp,
		"X-Robots-Tag":            "noindex",
	} {
		if got := rec.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestRecover(t *testing.T) {
	h := Recover(testLogger())(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("secret internal detail")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newReq(t))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("panic value leaked to client: %q", rec.Body.String())
	}
}

func TestRecoverRepanicsAbortHandler(t *testing.T) {
	h := Recover(testLogger())(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))
	defer func() {
		if v := recover(); v != http.ErrAbortHandler { //nolint:errorlint // asserting the exact panic value
			t.Fatalf("recovered %v, want http.ErrAbortHandler to propagate", v)
		}
	}()
	h.ServeHTTP(httptest.NewRecorder(), newReq(t))
	t.Fatal("ErrAbortHandler was swallowed")
}

func TestStatusRecorder(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		wantStatus int
		wantBytes  int
	}{
		{"write only means 200", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("hello"))
		}, http.StatusOK, 5},
		{"explicit status", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTeapot)
			_, _ = w.Write([]byte("ab"))
		}, http.StatusTeapot, 2},
		{"first WriteHeader wins", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			w.WriteHeader(http.StatusOK)
		}, http.StatusNotFound, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &statusRecorder{ResponseWriter: httptest.NewRecorder()}
			tt.handler(rec, newReq(t))
			if rec.status != tt.wantStatus || rec.bytes != tt.wantBytes {
				t.Errorf("got status %d bytes %d, want %d %d", rec.status, rec.bytes, tt.wantStatus, tt.wantBytes)
			}
		})
	}
}

func TestStatusRecorderUnwrap(t *testing.T) {
	inner := httptest.NewRecorder()
	rec := &statusRecorder{ResponseWriter: inner}
	// ResponseController finds Flush on the inner writer only through Unwrap.
	if err := http.NewResponseController(rec).Flush(); err != nil {
		t.Fatalf("Flush through recorder: %v", err)
	}
	if !inner.Flushed {
		t.Fatal("inner writer was not flushed")
	}
}
