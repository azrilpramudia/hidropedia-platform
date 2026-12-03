package password

import (
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	encoded, err := Hash("hydroponics secure passphrase")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("unexpected Argon2id parameters: %s", encoded)
	}
	if !Verify(encoded, "hydroponics secure passphrase") {
		t.Fatal("Verify() rejected the matching password")
	}
	if Verify(encoded, "another password") {
		t.Fatal("Verify() accepted a mismatched password")
	}
}

func TestHashUsesUniqueSaltAndValidateEnforcesLength(t *testing.T) {
	first, err := Hash("long enough password")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	second, err := Hash("long enough password")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if first == second {
		t.Fatal("same password produced identical hashes")
	}
	if err := Validate("short"); err == nil {
		t.Fatal("Validate() accepted a short password")
	}
}
