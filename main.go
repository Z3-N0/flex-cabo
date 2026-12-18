package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/config"
	"github.com/Z3-N0/flex-cabo/internal/server/daemon"
)

// version is overwritten at release time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "flex-cabo:", err)
		os.Exit(1)
	}
}

func run() error {
	const op = "main.run"

	appPath := flag.String("appconfig", config.DefaultAppPath, "path to app config JSON")
	infraPath := flag.String("infraconfig", config.DefaultInfraPath, "path to infra config JSON")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return nil
	}

	appConfig, err := config.LoadApp(*appPath)
	if err != nil {
		return err
	}
	infraConfig, err := config.LoadInfra(*infraPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(infraConfig.LogDir, 0o750); err != nil {
		return apperr.New(op, errcode.EInternal, "create log dir "+infraConfig.LogDir, err)
	}
	fileSink, err := flexlog.NewFileSink(filepath.Join(infraConfig.LogDir, "cabo.log"))
	if err != nil {
		return apperr.New(op, errcode.EInternal, "open log file", err)
	}

	logger := flexlog.New(
		flexlog.WithLevel(appConfig.LogLevel.Level),
		flexlog.WithSink(flexlog.Stdout),
		flexlog.WithSink(fileSink),
		flexlog.WithTimeFormat(flexlog.TimeRFC3339),
	)
	defer func() {
		if err := logger.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "close logger:", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info(ctx, "starting flex-cabo", "version", version)

	return daemon.Start(ctx, logger, appConfig, infraConfig)
}
