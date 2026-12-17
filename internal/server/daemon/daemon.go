package daemon

import (
	"context"
	"os"
	"path/filepath"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/config"
	"github.com/Z3-N0/flex-cabo/internal/server"
	"github.com/Z3-N0/flex-cabo/internal/store"
	"github.com/Z3-N0/flex-cabo/internal/web"
	"github.com/Z3-N0/flex-cabo/internal/web/session"
)

// Start builds the app and runs the HTTP server until ctx is cancelled.
func Start(ctx context.Context, logger *flexlog.Logger, appCfg *config.App, infraCfg *config.Infra) error {
	const op = "daemon.Start"

	if err := os.MkdirAll(infraCfg.DataDir, 0o750); err != nil {
		return apperr.New(op, errcode.EInternal, "create data dir", err)
	}

	st, err := store.Open(ctx, filepath.Join(infraCfg.DataDir, "cabo.db"))
	if err != nil {
		return err
	}
	defer func() {
		if err := st.Close(); err != nil {
			logger.Error(ctx, "close store", "err", err.Error())
		}
	}()

	sessions := session.NewManager(appCfg.SessionTTL.Duration)
	go sessions.Run(ctx) // cleanup loop; stops when ctx is cancelled

	handler, err := web.New(logger, sessions, st)
	if err != nil {
		return err
	}

	srv, err := server.New(ctx, appCfg.ListenAddr, appCfg.Timeouts, handler, logger)
	if err != nil {
		return err
	}
	logger.Info(ctx, "listening", "addr", srv.Addr())

	return srv.Run(ctx)
}
