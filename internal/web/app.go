package web

import (
	"net/http"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/store"
	"github.com/Z3-N0/flex-cabo/internal/web/middleware"
	"github.com/Z3-N0/flex-cabo/internal/web/ratelimit"
	"github.com/Z3-N0/flex-cabo/internal/web/session"
)

// app holds what handlers need. It grows with each step (sessions, store, hub).
type app struct {
	logger   *flexlog.Logger
	views    *renderer
	assets   http.Handler
	sessions *session.Manager
	store    *store.Store

	loginLimit    *ratelimit.Limiter
	registerLimit *ratelimit.Limiter
}

// New builds the app's HTTP handler. It fails if templates, translations or
// assets can't be loaded.
func New(logger *flexlog.Logger, sessions *session.Manager, st *store.Store) (http.Handler, error) {
	const op = "web.New"

	bundle, err := newBundle()
	if err != nil {
		return nil, err
	}
	views, err := newRenderer(bundle, logger)
	if err != nil {
		return nil, err
	}

	assetsHandler, err := assets()
	if err != nil {
		return nil, err
	}

	loginLimit, err := ratelimit.New(loginEvery, loginBurst)
	if err != nil {
		return nil, apperr.New(op, errcode.EWebInitFailed, "login rate limiter", err)
	}
	registerLimit, err := ratelimit.New(registerEvery, registerBurst)
	if err != nil {
		return nil, apperr.New(op, errcode.EWebInitFailed, "register rate limiter", err)
	}

	a := &app{
		logger:        logger,
		views:         views,
		assets:        assetsHandler,
		sessions:      sessions,
		store:         st,
		loginLimit:    loginLimit,
		registerLimit: registerLimit,
	}
	mux := http.NewServeMux()
	a.routes(mux)

	return middleware.Chain(mux,
		middleware.RequestID,       // first: everything after it logs with the ID
		middleware.Logging(logger), // outside Recover, so the 500 from a panic is logged
		middleware.Recover(logger),
		middleware.SecurityHeaders,
		// CSRF: rejects cross-site POST/PUT/DELETE using the browser's
		// Sec-Fetch-Site header (falls back to Origin vs Host). No tokens needed.
		http.NewCrossOriginProtection().Handler,
	), nil
}
