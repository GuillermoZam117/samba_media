package commands

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCanonicalJSONStable(t *testing.T) {
	a := map[string]any{"b": 1, "a": map[string]any{"z": "x", "y": true}, "c": []any{2, 1}}
	b := map[string]any{"c": []any{2, 1}, "a": map[string]any{"y": true, "z": "x"}, "b": 1}
	ca, err := CanonicalJSON(a)
	if err != nil {
		t.Fatalf("CanonicalJSON(a): %v", err)
	}
	cb, err := CanonicalJSON(b)
	if err != nil {
		t.Fatalf("CanonicalJSON(b): %v", err)
	}
	want := `{"a":{"y":true,"z":"x"},"b":1,"c":[2,1]}`
	if string(ca) != want || string(cb) != want {
		t.Fatalf("canonical = %s / %s, want %s", ca, cb, want)
	}
}

func TestNormalizePayloadAllowlist(t *testing.T) {
	if p, err := NormalizePayload(TypeScreenshot, nil); err != nil || p["format"] != "png" {
		t.Fatalf("screenshot defaults = %v, %v", p, err)
	}
	if _, err := NormalizePayload(TypeScreenshot, map[string]any{"shell": "id"}); err == nil {
		t.Fatal("screenshot accepted unknown option")
	}
	p, err := NormalizePayload(TypeReboot, map[string]any{"delaySeconds": float64(30), "reason": "maintenance"})
	if err != nil || p["delaySeconds"] != int64(30) || p["reason"] != "maintenance" {
		t.Fatalf("reboot normalize = %v, %v", p, err)
	}
	if _, err := NormalizePayload(TypeReboot, map[string]any{"delaySeconds": 99999}); err == nil {
		t.Fatal("reboot accepted delay out of range")
	}
	if _, err := NormalizePayload("shell", nil); err == nil {
		t.Fatal("unsupported type accepted")
	}
}

func TestSignVerifyAndTamper(t *testing.T) {
	signer, err := NewSigner("test-key", make([]byte, ed25519.SeedSize))
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}
	env := Envelope{
		CommandID: uuid.New(),
		TenantID:  uuid.New(),
		DeviceID:  uuid.New(),
		Type:      TypeReboot,
		Payload:   map[string]any{"delaySeconds": int64(5)},
		IssuedAt:  time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC),
		ExpiresAt: time.Date(2026, 12, 22, 12, 5, 0, 0, time.UTC),
		Nonce:     "nonce-1",
	}
	sig, err := signer.Sign(env)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	pub := signer.PublicKey()
	if err := Verify(pub, env, sig); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	tampered := env
	tampered.Payload = map[string]any{"delaySeconds": int64(6)}
	if err := Verify(pub, tampered, sig); err == nil {
		t.Fatal("Verify accepted tampered payload")
	}
	if err := Verify(pub, env, base64.StdEncoding.EncodeToString([]byte("bad"))); err == nil {
		t.Fatal("Verify accepted malformed signature")
	}
	var seed [32]byte
	parsed, err := NewSignerFromEncoded("k", base64.StdEncoding.EncodeToString(seed[:]))
	if err != nil || parsed.KeyID() != "k" {
		t.Fatalf("NewSignerFromEncoded: %v", err)
	}
	if _, err := ParsePublicKey(base64.StdEncoding.EncodeToString(pub)); err != nil {
		t.Fatalf("ParsePublicKey: %v", err)
	}
}
