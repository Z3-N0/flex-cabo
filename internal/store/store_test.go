package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

func openTest(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, path
}

func pragma(t *testing.T, s *Store, name string) string {
	t.Helper()
	var v string
	if err := s.sqlDB.QueryRowContext(t.Context(), "PRAGMA "+name).Scan(&v); err != nil {
		t.Fatalf("PRAGMA %s: %v", name, err)
	}
	return v
}

func TestOpenMigratesAndSetsPragmas(t *testing.T) {
	s, _ := openTest(t)

	for name, want := range map[string]string{
		"user_version": "1",
		"journal_mode": "wal",
		"foreign_keys": "1",
		"busy_timeout": "5000",
		"synchronous":  "1", // NORMAL
	} {
		if got := pragma(t, s, name); got != want {
			t.Errorf("PRAGMA %s = %q, want %q", name, got, want)
		}
	}
}

func TestOpenTwiceIsIdempotent(t *testing.T) {
	s, path := openTest(t)
	if _, err := s.CreateUser(t.Context(), "alice", "hash"); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	// Reopening must not re-run 0001 (CREATE TABLE would fail) or lose data.
	s2, err := Open(t.Context(), path)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer func() { _ = s2.Close() }()
	if _, err := s2.UserByName(t.Context(), "alice"); err != nil {
		t.Fatalf("user lost after reopen: %v", err)
	}
}

func TestOpenBadPath(t *testing.T) {
	_, err := Open(t.Context(), filepath.Join(t.TempDir(), "missing-dir", "x.db"))
	if !apperr.IsKind(err, errcode.EStoreOpenFailed) {
		t.Fatalf("err = %v, want EStoreOpenFailed", err)
	}
}

func TestOpenCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Open(ctx, filepath.Join(t.TempDir(), "x.db")); err == nil {
		t.Fatal("Open with cancelled ctx succeeded")
	}
}
