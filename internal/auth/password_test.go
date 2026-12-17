package auth

import (
	"strings"
	"testing"
)

func TestHashVerify(t *testing.T) {
	h := Hash("correct horse battery staple")

	if !strings.HasPrefix(h, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("unexpected format: %s", h)
	}
	if ok, err := Verify("correct horse battery staple", h); err != nil || !ok {
		t.Fatalf("Verify(correct) = %v, %v", ok, err)
	}
	if ok, err := Verify("wrong horse battery staple", h); err != nil || ok {
		t.Fatalf("Verify(wrong) = %v, %v", ok, err)
	}
}

func TestHashUsesRandomSalt(t *testing.T) {
	a, b := Hash("same password!"), Hash("same password!")
	if a == b {
		t.Fatal("two hashes of the same password are equal: salt not random")
	}
}

func TestVerifyMalformed(t *testing.T) {
	good := Hash("some password")
	parts := strings.Split(good, "$")
	for name, h := range map[string]string{
		"empty":        "",
		"bcrypt":       "$2a$10$abcdefghijklmnopqrstuv",
		"wrong algo":   strings.Replace(good, "argon2id", "argon2i", 1),
		"bad version":  strings.Replace(good, "v=19", "v=16", 1),
		"bad params":   strings.Replace(good, "m=19456,t=2,p=1", "m=x", 1),
		"bad salt":     strings.Join([]string{"", parts[1], parts[2], parts[3], "!!!", parts[5]}, "$"),
		"empty digest": strings.Join([]string{"", parts[1], parts[2], parts[3], parts[4], ""}, "$"),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Verify("some password", h); err == nil {
				t.Fatal("malformed hash accepted")
			}
		})
	}
}

func TestVerifyDummyNeverPanics(t *testing.T) {
	VerifyDummy("anything")
}
