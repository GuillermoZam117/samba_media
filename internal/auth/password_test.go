package auth

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	encoded, err := HashPassword("DemoPass123!")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$") {
		t.Fatalf("unexpected hash format: %q", encoded)
	}
	if !VerifyPassword(encoded, "DemoPass123!") {
		t.Error("VerifyPassword() = false, want true")
	}
	if VerifyPassword(encoded, "wrong-password") {
		t.Error("VerifyPassword(wrong) = true, want false")
	}
	if strings.Contains(encoded, "DemoPass123!") {
		t.Error("encoded hash must not contain the plaintext password")
	}
}

func TestHashPasswordRejectsEmpty(t *testing.T) {
	if _, err := HashPassword(""); err == nil {
		t.Fatal("HashPassword(empty) expected error")
	}
}

func TestHashPasswordUsesRandomSalt(t *testing.T) {
	a, err := HashPassword("same-password")
	if err != nil {
		t.Fatal(err)
	}
	b, err := HashPassword("same-password")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Error("two hashes of the same password must differ (random salt)")
	}
	if !VerifyPassword(a, "same-password") || !VerifyPassword(b, "same-password") {
		t.Error("both hashes must verify")
	}
}

func TestVerifyPasswordRejectsMalformed(t *testing.T) {
	for _, encoded := range []string{
		"",
		"plaintext",
		"$argon2id$v=19$m=65536,t=2,p=2$bad",
		"$argon2i$v=19$m=65536,t=2,p=2$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=0,t=2,p=2$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=65536,t=0,p=2$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=65536,t=2,p=0$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=65536,t=2,p=2$!!!$aGFzaA",
	} {
		if VerifyPassword(encoded, "x") {
			t.Errorf("VerifyPassword(%q) = true, want false", encoded)
		}
	}
}

func TestDummyHashIsValid(t *testing.T) {
	if !strings.HasPrefix(DummyHash, "$argon2id$") {
		t.Fatalf("DummyHash has unexpected format: %q", DummyHash)
	}
	if !VerifyPassword(DummyHash, "dummy-password-for-timing-only") {
		t.Error("DummyHash does not verify its own password")
	}
}
