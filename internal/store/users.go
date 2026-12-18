package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/store/db"
)

// User is a registered player. It's an alias so handlers use store.User and
// never import the generated package.
type User = db.User

// CreateUser stores a new user. A taken name (case-insensitive) is EConflict.
func (s *Store) CreateUser(ctx context.Context, name, pwHash string) (User, error) {
	return createUser(ctx, s.q, name, pwHash)
}

// createUser takes the queries to use, so a future transaction can pass its
// own (q.WithTx) instead of s.q.
func createUser(ctx context.Context, q *db.Queries, name, pwHash string) (User, error) {
	const op = "store.createUser"

	u, err := q.CreateUser(ctx, db.CreateUserParams{
		Name:      name,
		PwHash:    pwHash,
		CreatedAt: time.Now().Unix(),
	})
	if err != nil {
		var se *sqlite.Error
		if errors.As(err, &se) && se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return User{}, apperr.New(op, errcode.EConflict, "name taken", err)
		}
		return User{}, apperr.New(op, errcode.EStoreQueryFailed, "insert user", err)
	}
	return u, nil
}

// UserByName finds a user by name, ignoring case. A missing user is ENotFound.
func (s *Store) UserByName(ctx context.Context, name string) (User, error) {
	const op = "store.UserByName"

	u, err := s.q.UserByName(ctx, name)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, apperr.New(op, errcode.ENotFound, "no such user", err)
	}
	if err != nil {
		return User{}, apperr.New(op, errcode.EStoreQueryFailed, "select user", err)
	}
	return u, nil
}
