// Package auth hashes and verifies passwords with argon2id.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

// OWASP's recommended argon2id settings: 19 MiB, 2 passes, 1 thread.
// They're stored inside every hash, so raising them later doesn't break
// existing hashes: Verify reads the parameters from the hash itself.
const (
	memoryKiB = 19 * 1024
	passes    = 2
	threads   = 1
	saltLen   = 16
	keyLen    = 32
)

// Hash returns pw hashed with a random salt, in the standard PHC format:
// $argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>
func Hash(pw string) string {
	salt := make([]byte, saltLen)
	_, _ = rand.Read(salt) // crypto/rand.Read never returns an error (Go 1.24+)
	key := argon2.IDKey([]byte(pw), salt, passes, memoryKiB, threads, keyLen)

	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memoryKiB, passes, threads, b64.EncodeToString(salt), b64.EncodeToString(key))
}

// Verify reports whether pw matches encoded. A malformed hash is an error,
// not a mismatch, so a corrupted DB row is noticed instead of looking like a
// wrong password.
func Verify(pw, encoded string) (bool, error) {
	const op = "auth.Verify"

	// "", "argon2id", "v=19", "m=..,t=..,p=..", salt, hash
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, apperr.New(op, errcode.EInternal, "not an argon2id hash", nil)
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, apperr.New(op, errcode.EInternal, "unsupported argon2 version", err)
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false, apperr.New(op, errcode.EInternal, "bad argon2 parameters", err)
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, apperr.New(op, errcode.EInternal, "bad salt", err)
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil || len(want) == 0 || len(want) > 1024 {
		return false, apperr.New(op, errcode.EInternal, "bad hash", err)
	}
	wantLen := uint32(len(want)) //nolint:gosec // bounded to 1..1024 just above

	got := argon2.IDKey([]byte(pw), salt, t, m, p, wantLen)
	// Constant time: the comparison doesn't leak how many bytes matched.
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// dummyHash is verified against when a login names an unknown user, so that
// login takes the same time whether or not the name exists. Computed once,
// on first use, so tests and startup don't pay for it up front.
var dummyHash = sync.OnceValue(func() string { return Hash("dummy password for timing") })

// VerifyDummy burns the same time as a real Verify and always fails.
func VerifyDummy(pw string) {
	_, _ = Verify(pw, dummyHash())
}
