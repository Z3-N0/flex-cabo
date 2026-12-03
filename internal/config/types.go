package config

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/Z3-N0/flexlog/v2"
)

type Duration struct{ time.Duration }

func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	var err error
	d.Duration, err = time.ParseDuration(s)
	return err
}

// LogLevel wraps flexlog.Level so it can be written as "info" in JSON.
type LogLevel struct{ flexlog.Level }

var logLevels = map[string]flexlog.Level{
	"trace": flexlog.LevelTrace,
	"debug": flexlog.LevelDebug,
	"info":  flexlog.LevelInfo,
	"warn":  flexlog.LevelWarn,
	"error": flexlog.LevelError,
}

func (l *LogLevel) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	lvl, ok := logLevels[s]
	if !ok {
		return fmt.Errorf("unknown log level %q", s)
	}
	l.Level = lvl
	return nil
}
