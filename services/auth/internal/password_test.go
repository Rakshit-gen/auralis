package internal

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestCheckPasswordOnlyAcceptsWhatBcryptCanHash(t *testing.T) {
	for _, pw := range []string{"abcdefghi1", strings.Repeat("a", 71) + "1", strings.Repeat("é", 35) + "1"} {
		if err := checkPassword(pw); err != nil {
			t.Fatalf("%d bytes rejected: %v", len(pw), err)
		}
		if _, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost); err != nil {
			t.Fatalf("%d bytes accepted but cannot be hashed: %v", len(pw), err)
		}
	}
	for _, pw := range []string{strings.Repeat("a", 72) + "1", strings.Repeat("é", 36) + "1"} {
		if checkPassword(pw) == nil {
			t.Fatalf("%d bytes accepted, bcrypt would refuse it", len(pw))
		}
	}
}
