package config

import (
	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

const DefaultInfraPath = "config/infraconfig.json"

// Infra holds settings for where the application keeps things on disk.
type Infra struct {
	DataDir string `json:"dataDir"`
	LogDir  string `json:"logDir"`
}

// DefaultInfra returns the values used for fields missing from the config file.
func DefaultInfra() Infra {
	return Infra{
		DataDir: "data",
		LogDir:  "logs",
	}
}

// LoadInfra reads the infra config at path on top of DefaultInfra and validates it.
func LoadInfra(path string) (*Infra, error) {
	const op = "config.LoadInfra"

	cfg := DefaultInfra()
	if err := readJSON(op, path, &cfg); err != nil {
		return nil, err
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (i *Infra) validate() error {
	const op = "config.Infra.validate"

	if i.DataDir == "" {
		return apperr.New(op, errcode.EConfigInvalid, "dataDir must not be empty", nil)
	}
	if i.LogDir == "" {
		return apperr.New(op, errcode.EConfigInvalid, "logDir must not be empty", nil)
	}
	return nil
}
