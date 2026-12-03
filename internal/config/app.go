package config

import (
	"net"
	"time"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

const DefaultAppPath = "config/appconfig.json"

type App struct {
	ListenAddr string   `json:"listenAddr"`
	SessionTTL Duration `json:"sessionTTL"`
	LogLevel   LogLevel `json:"logLevel"`
}

func DefaultApp() App {
	return App{
		ListenAddr: "127.0.0.1:8080",
		SessionTTL: Duration{168 * time.Hour},
		LogLevel:   LogLevel{flexlog.LevelInfo},
	}
}

func LoadApp(path string) (*App, error) {
	const op = "config.LoadApp"

	cfg := DefaultApp()
	if err := readJSON(op, path, &cfg); err != nil {
		return nil, err
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (a *App) validate() error {
	const op = "config.App.validate"

	if _, _, err := net.SplitHostPort(a.ListenAddr); err != nil {
		return apperr.New(op, errcode.EConfigInvalid, "listenAddr must be host:port", err)
	}
	if a.SessionTTL.Duration <= 0 {
		return apperr.New(op, errcode.EConfigInvalid, "sessionTTL must be positive", nil)
	}
	return nil
}
