// Package server runs the HTTP server: bind, serve, graceful shutdown.
package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/config"
)

// Server is an HTTP server already bound to its listener.
type Server struct {
	srv             *http.Server
	ln              net.Listener
	shutdownTimeout time.Duration
	logger          *flexlog.Logger
}

// New binds addr and configures the server. Binding here instead of in Run
// means a busy port is a real startup error, not a guess after a sleep.
func New(ctx context.Context, addr string, t config.Timeouts, handler http.Handler, logger *flexlog.Logger) (*Server, error) {
	const op = "server.New"

	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return nil, apperr.New(op, errcode.EServerListenFailed, "listen on "+addr, err)
	}

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: t.ReadHeader.Duration,
		ReadTimeout:       t.Read.Duration,
		WriteTimeout:      t.Write.Duration,
		IdleTimeout:       t.Idle.Duration,
	}

	return &Server{
		srv:             srv,
		ln:              ln,
		shutdownTimeout: t.Shutdown.Duration,
		logger:          logger,
	}, nil
}

// Addr returns the bound address (the real port when addr was ":0").
func (s *Server) Addr() string {
	return s.ln.Addr().String()
}

// RegisterOnShutdown runs f when shutdown starts. Shutdown does not close
// hijacked connections (WebSockets), so the hub registers its close here.
func (s *Server) RegisterOnShutdown(f func()) {
	s.srv.RegisterOnShutdown(f)
}

// Run serves until ctx is cancelled, then shuts down gracefully: it stops
// accepting new connections and waits up to the shutdown timeout for
// in-flight requests to finish.
func (s *Server) Run(ctx context.Context) error {
	const op = "server.Run"

	// Buffered so the goroutine can always send and exit, even if Run has returned.
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.srv.Serve(s.ln)
	}()

	select {
	case err := <-errCh:
		return apperr.New(op, errcode.EInternal, "serve", err)
	case <-ctx.Done():
	}

	s.logger.Info(ctx, "shutting down", "timeout", s.shutdownTimeout.String())

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.shutdownTimeout)
	defer cancel()

	if err := s.srv.Shutdown(shutdownCtx); err != nil {
		_ = s.srv.Close()
		return apperr.New(op, errcode.EServerShutdownFailed, "graceful shutdown", err)
	}

	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return apperr.New(op, errcode.EInternal, "serve", err)
	}

	s.logger.Info(ctx, "server stopped")
	return nil
}
