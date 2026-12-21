package auth

import (
	"testing"
	"time"
)

// RFC 6238 test secret for SHA1: ASCII "12345678901234567890".
const rfcSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestGenerateTOTP(t *testing.T) {
	code, err := GenerateTOTP(rfcSecret, time.Unix(59, 0).UTC())
	if err != nil {
		t.Fatalf("GenerateTOTP() error = %v", err)
	}
	// RFC 6238 T=59 gives 94287082; 6-digit truncation is 287082.
	if code != "287082" {
		t.Errorf("GenerateTOTP(T=59) = %s, want 287082", code)
	}
}

func TestVerifyTOTPAcceptsCurrentAndSkew(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	code, err := GenerateTOTP(rfcSecret, now)
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyTOTP(rfcSecret, code, now) {
		t.Error("VerifyTOTP(current) = false, want true")
	}
	if !VerifyTOTP(rfcSecret, code, now.Add(30*time.Second)) {
		t.Error("VerifyTOTP(+30s skew) = false, want true")
	}
	if !VerifyTOTP(rfcSecret, code, now.Add(-30*time.Second)) {
		t.Error("VerifyTOTP(-30s skew) = false, want true")
	}
	if VerifyTOTP(rfcSecret, code, now.Add(90*time.Second)) {
		t.Error("VerifyTOTP(+90s) = true, want false")
	}
}

func TestVerifyTOTPRejectsInvalid(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	for _, code := range []string{"", "12345", "1234567", "abcdef", "12 456"} {
		if VerifyTOTP(rfcSecret, code, now) {
			t.Errorf("VerifyTOTP(%q) = true, want false", code)
		}
	}
	if VerifyTOTP("not-base32!!!", "123456", now) {
		t.Error("VerifyTOTP with invalid secret = true, want false")
	}
}

func TestGenerateTOTPSecret(t *testing.T) {
	a, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("GenerateTOTPSecret() error = %v", err)
	}
	b, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) < 16 {
		t.Errorf("secret too short: %d", len(a))
	}
	if a == b {
		t.Error("two generated secrets must differ")
	}
	code, err := GenerateTOTP(a, time.Now())
	if err != nil || len(code) != 6 {
		t.Errorf("generated secret cannot produce code: %q, %v", code, err)
	}
}
