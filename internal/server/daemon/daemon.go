// Package daemon is the composition root: it creates every dependency and
// wires them together.
package daemon

import (
	"context"
	"net/http"
	"os"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/config"
	"github.com/Z3-N0/flex-cabo/internal/server"
)

// Start builds the app and runs the HTTP server until ctx is cancelled.
func Start(ctx context.Context, logger *flexlog.Logger, appCfg *config.App, infraCfg *config.Infra) error {
	const op = "daemon.Start"

	if err := os.MkdirAll(infraCfg.DataDir, 0o750); err != nil {
		return apperr.New(op, errcode.EInternal, "create data dir", err)
	}

	mux := http.NewServeMux() // replaced by the web app in the next step

	srv, err := server.New(ctx, appCfg.ListenAddr, appCfg.Timeouts, mux, logger)
	if err != nil {
		return err
	}
	logger.Info(ctx, "listening", "addr", srv.Addr())

	return srv.Run(ctx)
}
