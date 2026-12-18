// Package store is the SQLite database: migrations and queries.
package store

//go:generate go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite" // registers the "sqlite" driver

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/store/db"
)

// Store wraps the database. Handlers use its methods, never SQL directly.
type Store struct {
	sqlDB *sql.DB
	q     *db.Queries
}

// Open opens (or creates) the database file, sets connection pragmas and
// brings the schema up to date.
func Open(ctx context.Context, path string) (*Store, error) {
	const op = "store.Open"

	// Pragmas in the DSN are applied to every new connection, not just one.
	dsn := "file:" + path +
		"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"

	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, apperr.New(op, errcode.EStoreOpenFailed, "open "+path, err)
	}
	// SQLite allows one writer at a time; one connection means "database is
	// locked" can't happen.
	sqlDB.SetMaxOpenConns(1)

	// sql.Open doesn't connect; Ping does (and creates the file).
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, apperr.New(op, errcode.EStoreOpenFailed, "connect to "+path, err)
	}

	if err := migrate(ctx, sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err // already an apperr with op "store.migrate"
	}

	return &Store{sqlDB: sqlDB, q: db.New(sqlDB)}, nil
}

// Close closes the database. Call it once, at shutdown.
func (s *Store) Close() error {
	const op = "store.Close"
	if err := s.sqlDB.Close(); err != nil {
		return apperr.New(op, errcode.EInternal, "close database", err)
	}
	return nil
}
