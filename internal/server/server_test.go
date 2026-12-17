package server

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/config"
)

func testLogger() *flexlog.Logger {
	return flexlog.New(flexlog.WithSink(flexlog.NewWriterSink(io.Discard)))
}

func testTimeouts(shutdown time.Duration) config.Timeouts {
	t := config.DefaultApp().Timeouts
	t.Shutdown = config.Duration{Duration: shutdown}
	return t
}

// get does a GET and returns status and body. It returns an error instead of
// calling t.Fatal so it can be used from other goroutines.
func get(ctx context.Context, url string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), err
}

// waitRun waits for Run to return, failing the test if it takes too long.
func waitRun(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return")
		return nil
	}
}

func TestServeAndShutdown(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	})
	srv, err := New(t.Context(), "127.0.0.1:0", testTimeouts(time.Second), handler, testLogger())
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx) }()

	// The listener is bound in New, so the server is reachable right away.
	code, body, err := get(t.Context(), "http://"+srv.Addr()+"/")
	if err != nil {
		t.Fatal(err)
	}
	if code != http.StatusOK || body != "ok" {
		t.Fatalf("GET / = %d %q, want 200 \"ok\"", code, body)
	}

	cancel()
	if err := waitRun(t, done); err != nil {
		t.Fatalf("Run after cancel = %v, want nil", err)
	}
}

func TestShutdownWaitsForInFlightRequest(t *testing.T) {
	started := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		time.Sleep(200 * time.Millisecond)
		_, _ = io.WriteString(w, "finished")
	})
	srv, err := New(t.Context(), "127.0.0.1:0", testTimeouts(5*time.Second), handler, testLogger())
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx) }()

	type result struct {
		code int
		body string
		err  error
	}
	resCh := make(chan result, 1)
	go func() {
		code, body, err := get(context.Background(), "http://"+srv.Addr()+"/")
		resCh <- result{code, body, err}
	}()

	<-started
	cancel() // shut down while the request is still running

	if err := waitRun(t, done); err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
	res := <-resCh
	if res.err != nil {
		t.Fatalf("in-flight request: %v", res.err)
	}
	if res.code != http.StatusOK || res.body != "finished" {
		t.Fatalf("in-flight request = %d %q, want 200 \"finished\"", res.code, res.body)
	}
}

func TestShutdownTimeout(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	handler := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release // never finishes on its own
	})
	srv, err := New(t.Context(), "127.0.0.1:0", testTimeouts(50*time.Millisecond), handler, testLogger())
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx) }()

	go func() {
		_, _, _ = get(context.Background(), "http://"+srv.Addr()+"/") // fails once the server force-closes
	}()

	<-started
	cancel()

	if err := waitRun(t, done); !apperr.IsKind(err, errcode.EServerShutdownFailed) {
		t.Fatalf("Run = %v, want kind EServerShutdownFailed", err)
	}
}

func TestNewAddrInUse(t *testing.T) {
	first, err := New(t.Context(), "127.0.0.1:0", testTimeouts(time.Second), http.NotFoundHandler(), testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = first.ln.Close() })

	_, err = New(t.Context(), first.Addr(), testTimeouts(time.Second), http.NotFoundHandler(), testLogger())
	if !apperr.IsKind(err, errcode.EServerListenFailed) {
		t.Fatalf("New on busy port = %v, want kind EServerListenFailed", err)
	}
}
