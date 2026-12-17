package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strconv"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

// migrations holds the schema files. Never edit a merged migration: a
// database that already ran it won't run it again. Add a new file instead.
//
//go:embed migrations/*.sql
var migrations embed.FS

// migrate applies every migration newer than the database's user_version, in
// order, each in its own transaction. File 0003_x.sql moves user_version to 3.
func migrate(ctx context.Context, sqlDB *sql.DB) error {
	const op = "store.migrate"

	var current int
	if err := sqlDB.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return apperr.New(op, errcode.EStoreMigrateFailed, "read user_version", err)
	}

	// Glob returns names sorted, which is why the numbers are zero-padded.
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return apperr.New(op, errcode.EStoreMigrateFailed, "list migrations", err)
	}

	for _, name := range names {
		base := path.Base(name)
		if len(base) < 4 {
			return apperr.New(op, errcode.EStoreMigrateFailed, "bad migration name "+base, nil)
		}
		n, err := strconv.Atoi(base[:4])
		if err != nil {
			return apperr.New(op, errcode.EStoreMigrateFailed, "bad migration number in "+base, err)
		}
		if n <= current {
			continue
		}
		if err := applyMigration(ctx, sqlDB, name, n); err != nil {
			return apperr.New(op, errcode.EStoreMigrateFailed, "apply "+base, err)
		}
		current = n
	}
	return nil
}

// applyMigration runs one file and sets user_version in a single transaction.
// SQLite schema changes are transactional, so a failure leaves the DB as before.
// It's a separate function so the deferred Rollback runs once per file, not at
// the end of the whole loop.
func applyMigration(ctx context.Context, sqlDB *sql.DB, name string, n int) error {
	body, err := migrations.ReadFile(name)
	if err != nil {
		return err
	}

	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // no-op after a successful Commit

	if _, err := tx.ExecContext(ctx, string(body)); err != nil {
		return err
	}
	// PRAGMA can't take ? parameters; n is an int we parsed, so Sprintf is safe.
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", n)); err != nil {
		return err
	}
	return tx.Commit()
}
