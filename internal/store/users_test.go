package store

import (
	"testing"
	"time"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

func TestCreateAndFindUser(t *testing.T) {
	s, _ := openTest(t)
	before := time.Now().Unix()

	u, err := s.CreateUser(t.Context(), "Pramesh", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID == 0 || u.Name != "Pramesh" || u.PwHash != "hash" || u.CreatedAt < before {
		t.Fatalf("CreateUser = %+v", u)
	}

	// Lookup ignores case but returns the name as it was registered.
	got, err := s.UserByName(t.Context(), "PRAMESH")
	if err != nil {
		t.Fatal(err)
	}
	if got != u {
		t.Fatalf("UserByName = %+v, want %+v", got, u)
	}
}

func TestCreateUserNameTaken(t *testing.T) {
	s, _ := openTest(t)
	if _, err := s.CreateUser(t.Context(), "alice", "h1"); err != nil {
		t.Fatal(err)
	}
	_, err := s.CreateUser(t.Context(), "ALICE", "h2")
	if !apperr.IsKind(err, errcode.EConflict) {
		t.Fatalf("err = %v, want EConflict", err)
	}
}

func TestUserByNameNotFound(t *testing.T) {
	s, _ := openTest(t)
	_, err := s.UserByName(t.Context(), "nobody")
	if !apperr.IsKind(err, errcode.ENotFound) {
		t.Fatalf("err = %v, want ENotFound", err)
	}
}
