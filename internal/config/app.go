package config

import (
	"net"
	"time"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

const DefaultAppPath = "config/appconfig.json"

// Timeouts configures the HTTP server.
type Timeouts struct {
	ReadHeader Duration `json:"readHeader"`
	Read       Duration `json:"read"`
	Write      Duration `json:"write"`
	Idle       Duration `json:"idle"`
	Shutdown   Duration `json:"shutdown"`
}

type App struct {
	ListenAddr string   `json:"listenAddr"`
	SessionTTL Duration `json:"sessionTTL"`
	LogLevel   LogLevel `json:"logLevel"`
	Timeouts   Timeouts `json:"timeouts"`
}

func DefaultApp() App {
	return App{
		ListenAddr: "127.0.0.1:8080",
		SessionTTL: Duration{168 * time.Hour},
		LogLevel:   LogLevel{flexlog.LevelInfo},
		Timeouts: Timeouts{
			ReadHeader: Duration{5 * time.Second},
			Read:       Duration{15 * time.Second},
			Write:      Duration{15 * time.Second},
			Idle:       Duration{60 * time.Second},
			Shutdown:   Duration{10 * time.Second},
		},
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

	// 0 means "no timeout" in net/http, so all must be positive.
	timeouts := []struct {
		name string
		d    Duration
	}{
		{"timeouts.readHeader", a.Timeouts.ReadHeader},
		{"timeouts.read", a.Timeouts.Read},
		{"timeouts.write", a.Timeouts.Write},
		{"timeouts.idle", a.Timeouts.Idle},
		{"timeouts.shutdown", a.Timeouts.Shutdown},
	}
	for _, t := range timeouts {
		if t.d.Duration <= 0 {
			return apperr.New(op, errcode.EConfigInvalid, t.name+" must be positive", nil)
		}
	}
	return nil
}
