package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Z3-N0/flexlog/v2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

// writeFile writes content to a file in a fresh temp dir and returns its path.
func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadApp(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		want     *App
		wantKind errcode.ErrCode
	}{
		{
			name: "all fields",
			content: `{"listenAddr": "0.0.0.0:9000", "sessionTTL": "1h", "logLevel": "debug",
				"timeouts": {"readHeader": "1s", "read": "2s", "write": "3s", "idle": "4s", "shutdown": "5s"}}`,
			want: &App{
				ListenAddr: "0.0.0.0:9000",
				SessionTTL: Duration{time.Hour},
				LogLevel:   LogLevel{flexlog.LevelDebug},
				Timeouts: Timeouts{
					ReadHeader: Duration{time.Second},
					Read:       Duration{2 * time.Second},
					Write:      Duration{3 * time.Second},
					Idle:       Duration{4 * time.Second},
					Shutdown:   Duration{5 * time.Second},
				},
			},
		},
		{
			name:    "missing fields keep defaults",
			content: `{"logLevel": "warn"}`,
			want: func() *App {
				a := DefaultApp()
				a.LogLevel = LogLevel{flexlog.LevelWarn}
				return &a
			}(),
		},
		{
			name:    "partial timeouts keep other defaults",
			content: `{"timeouts": {"idle": "2m"}}`,
			want: func() *App {
				a := DefaultApp()
				a.Timeouts.Idle = Duration{2 * time.Minute}
				return &a
			}(),
		},
		{
			name:    "empty object is all defaults",
			content: `{}`,
			want:    func() *App { a := DefaultApp(); return &a }(),
		},
		{name: "unknown field", content: `{"sesionTTL": "1h"}`, wantKind: errcode.EConfigLoadFailed},
		{name: "bad duration", content: `{"sessionTTL": "forever"}`, wantKind: errcode.EConfigLoadFailed},
		{name: "unknown log level", content: `{"logLevel": "inof"}`, wantKind: errcode.EConfigLoadFailed},
		{name: "trailing data", content: `{} {}`, wantKind: errcode.EConfigLoadFailed},
		{name: "empty file", content: ``, wantKind: errcode.EConfigLoadFailed},
		{name: "listenAddr without port", content: `{"listenAddr": "127.0.0.1"}`, wantKind: errcode.EConfigInvalid},
		{name: "zero sessionTTL", content: `{"sessionTTL": "0s"}`, wantKind: errcode.EConfigInvalid},
		{name: "negative sessionTTL", content: `{"sessionTTL": "-1h"}`, wantKind: errcode.EConfigInvalid},
		{name: "unknown timeouts field", content: `{"timeouts": {"wirte": "1s"}}`, wantKind: errcode.EConfigLoadFailed},
		{name: "zero readHeader timeout", content: `{"timeouts": {"readHeader": "0s"}}`, wantKind: errcode.EConfigInvalid},
		{name: "zero read timeout", content: `{"timeouts": {"read": "0s"}}`, wantKind: errcode.EConfigInvalid},
		{name: "zero write timeout", content: `{"timeouts": {"write": "0s"}}`, wantKind: errcode.EConfigInvalid},
		{name: "zero idle timeout", content: `{"timeouts": {"idle": "0s"}}`, wantKind: errcode.EConfigInvalid},
		{name: "negative shutdown timeout", content: `{"timeouts": {"shutdown": "-1s"}}`, wantKind: errcode.EConfigInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoadApp(writeFile(t, tt.content))

			if tt.want == nil {
				if !apperr.IsKind(err, tt.wantKind) {
					t.Fatalf("err = %v, want kind %v", err, tt.wantKind)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if *got != *tt.want {
				t.Errorf("got %+v, want %+v", *got, *tt.want)
			}
		})
	}
}

func TestLoadInfra(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		want     *Infra
		wantKind errcode.ErrCode
	}{
		{
			name:    "all fields",
			content: `{"dataDir": "/var/lib/cabo", "logDir": "/var/log/cabo"}`,
			want:    &Infra{DataDir: "/var/lib/cabo", LogDir: "/var/log/cabo"},
		},
		{
			name:    "missing fields keep defaults",
			content: `{"dataDir": "d"}`,
			want:    &Infra{DataDir: "d", LogDir: "logs"},
		},
		{name: "unknown field", content: `{"dbHost": "x"}`, wantKind: errcode.EConfigLoadFailed},
		{name: "empty dataDir", content: `{"dataDir": ""}`, wantKind: errcode.EConfigInvalid},
		{name: "empty logDir", content: `{"logDir": ""}`, wantKind: errcode.EConfigInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoadInfra(writeFile(t, tt.content))

			if tt.want == nil {
				if !apperr.IsKind(err, tt.wantKind) {
					t.Fatalf("err = %v, want kind %v", err, tt.wantKind)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if *got != *tt.want {
				t.Errorf("got %+v, want %+v", *got, *tt.want)
			}
		})
	}
}

func TestReadJSONFileErrors(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		_, err := LoadApp(filepath.Join(t.TempDir(), "nope.json"))
		if !apperr.IsKind(err, errcode.EConfigLoadFailed) {
			t.Fatalf("err = %v, want kind EConfigLoadFailed", err)
		}
	})

	t.Run("file too large", func(t *testing.T) {
		big := `{"listenAddr": "127.0.0.1:8080"` + strings.Repeat(" ", maxConfigSize) + `}`
		_, err := LoadApp(writeFile(t, big))
		if !apperr.IsKind(err, errcode.EConfigLoadFailed) {
			t.Fatalf("err = %v, want kind EConfigLoadFailed", err)
		}
	})
}

// The committed config files must always load.
func TestCommittedConfigsLoad(t *testing.T) {
	if _, err := LoadApp(filepath.Join("..", "..", DefaultAppPath)); err != nil {
		t.Errorf("LoadApp(%s): %v", DefaultAppPath, err)
	}
	if _, err := LoadInfra(filepath.Join("..", "..", DefaultInfraPath)); err != nil {
		t.Errorf("LoadInfra(%s): %v", DefaultInfraPath, err)
	}
}
