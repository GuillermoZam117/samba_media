// Package commands contains the command allowlist, payload normalization and
// Ed25519 signing over canonical JSON shared by the API and the agent.
package commands

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// Allowed command types for v1.
const (
	TypeScreenshot = "screenshot"
	TypeReboot     = "reboot"
)

// Envelope is the exact signed content of a command. Times are UTC and the
// payload is normalized before signing.
type Envelope struct {
	CommandID uuid.UUID      `json:"commandId"`
	TenantID  uuid.UUID      `json:"tenantId"`
	DeviceID  uuid.UUID      `json:"deviceId"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	IssuedAt  time.Time      `json:"issuedAt"`
	ExpiresAt time.Time      `json:"expiresAt"`
	Nonce     string         `json:"nonce"`
}

// AllowedType reports whether typ is in the v1 command allowlist.
func AllowedType(typ string) bool {
	return typ == TypeScreenshot || typ == TypeReboot
}

// NormalizePayload validates the allowlist of payload keys and returns a
// deterministic map suitable for canonical signing and JSON storage.
func NormalizePayload(typ string, in map[string]any) (map[string]any, error) {
	out := map[string]any{}
	switch typ {
	case TypeScreenshot:
		for k, v := range in {
			switch k {
			case "format":
				s, ok := v.(string)
				if !ok || s != "png" {
					return nil, errors.New("screenshot format only supports png")
				}
				out["format"] = "png"
			default:
				return nil, fmt.Errorf("unsupported screenshot option %q", k)
			}
		}
		if _, ok := out["format"]; !ok {
			out["format"] = "png"
		}
	case TypeReboot:
		for k, v := range in {
			switch k {
			case "delaySeconds":
				n, err := toInt64(v)
				if err != nil || n < 0 || n > 3600 {
					return nil, errors.New("reboot delaySeconds must be an integer between 0 and 3600")
				}
				out["delaySeconds"] = n
			case "reason":
				s, ok := v.(string)
				if !ok || len(s) > 200 {
					return nil, errors.New("reboot reason must be a string of at most 200 characters")
				}
				out["reason"] = s
			default:
				return nil, fmt.Errorf("unsupported reboot option %q", k)
			}
		}
	default:
		return nil, fmt.Errorf("unsupported command type %q", typ)
	}
	return out, nil
}

func toInt64(v any) (int64, error) {
	switch n := v.(type) {
	case int:
		return int64(n), nil
	case int64:
		return n, nil
	case float64:
		if n != float64(int64(n)) {
			return 0, errors.New("not an integer")
		}
		return int64(n), nil
	case json.Number:
		return n.Int64()
	default:
		return 0, errors.New("not a number")
	}
}

// CanonicalJSON serializes v as deterministic JSON: object keys sorted and no
// insignificant whitespace.
func CanonicalJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var generic any
	if err := dec.Decode(&generic); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := writeCanonical(&buf, generic); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeCanonical(buf *bytes.Buffer, v any) error {
	switch t := v.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if t {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case string:
		raw, err := json.Marshal(t)
		if err != nil {
			return err
		}
		buf.Write(raw)
	case json.Number:
		// Validate the literal and emit it without quotes.
		if _, err := strconv.ParseInt(t.String(), 10, 64); err != nil {
			if _, err2 := strconv.ParseFloat(t.String(), 64); err2 != nil {
				return fmt.Errorf("invalid number %q", t.String())
			}
		}
		buf.WriteString(t.String())
	case []any:
		buf.WriteByte('[')
		for i, item := range t {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeCanonical(buf, item); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			key, err := json.Marshal(k)
			if err != nil {
				return err
			}
			buf.Write(key)
			buf.WriteByte(':')
			if err := writeCanonical(buf, t[k]); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	default:
		return fmt.Errorf("unsupported canonical JSON type %T", v)
	}
	return nil
}

// Normalize returns a copy of env with UTC microsecond times and a normalized
// payload. Microsecond precision matches PostgreSQL timestamptz so signatures
// remain stable after the command is persisted and delivered to the agent.
func (e Envelope) Normalize() Envelope {
	if e.Payload == nil {
		e.Payload = map[string]any{}
	}
	e.IssuedAt = e.IssuedAt.UTC().Truncate(time.Microsecond)
	e.ExpiresAt = e.ExpiresAt.UTC().Truncate(time.Microsecond)
	return e
}

// Signer signs commands with an Ed25519 private key.
type Signer struct {
	keyID   string
	private ed25519.PrivateKey
	public  ed25519.PublicKey
}

// NewSigner creates a signer from a 32-byte Ed25519 seed.
func NewSigner(keyID string, seed []byte) (*Signer, error) {
	if keyID == "" {
		return nil, errors.New("commands: key id is required")
	}
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("commands: signing seed must be %d bytes, got %d", ed25519.SeedSize, len(seed))
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)
	return &Signer{keyID: keyID, private: priv, public: pub}, nil
}

// NewSignerFromEncoded accepts a 32-byte seed encoded in base64 or hex.
func NewSignerFromEncoded(keyID, encoded string) (*Signer, error) {
	seed, err := DecodeSeed(encoded)
	if err != nil {
		return nil, err
	}
	return NewSigner(keyID, seed)
}

// DecodeSeed decodes a 32-byte seed from base64 (standard or raw URL) or hex.
func DecodeSeed(encoded string) ([]byte, error) {
	encoded = trimSpace(encoded)
	if raw, err := base64.StdEncoding.DecodeString(encoded); err == nil && len(raw) == ed25519.SeedSize {
		return raw, nil
	}
	if raw, err := base64.RawURLEncoding.DecodeString(encoded); err == nil && len(raw) == ed25519.SeedSize {
		return raw, nil
	}
	if raw, err := hex.DecodeString(encoded); err == nil && len(raw) == ed25519.SeedSize {
		return raw, nil
	}
	return nil, errors.New("commands: signing seed must be 32 bytes encoded as base64 or hex")
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

// KeyID returns the signer key identifier.
func (s *Signer) KeyID() string { return s.keyID }

// PublicKey returns the Ed25519 public key.
func (s *Signer) PublicKey() ed25519.PublicKey { return append(ed25519.PublicKey(nil), s.public...) }

// Sign signs the envelope over canonical JSON and returns base64 standard encoding.
func (s *Signer) Sign(env Envelope) (string, error) {
	raw, err := CanonicalJSON(env.Normalize())
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ed25519.Sign(s.private, raw)), nil
}

// Verify checks a base64 signature over the envelope canonical JSON.
func Verify(pub ed25519.PublicKey, env Envelope, signature string) error {
	if len(pub) != ed25519.PublicKeySize {
		return errors.New("commands: invalid public key")
	}
	sig, err := base64.StdEncoding.DecodeString(signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return errors.New("commands: malformed signature")
	}
	raw, err := CanonicalJSON(env.Normalize())
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, raw, sig) {
		return errors.New("commands: invalid signature")
	}
	return nil
}

// ParsedPublicKey is a convenience to decode a base64 public key.
func ParsePublicKey(encoded string) (ed25519.PublicKey, error) {
	encoded = trimSpace(encoded)
	if raw, err := base64.StdEncoding.DecodeString(encoded); err == nil && len(raw) == ed25519.PublicKeySize {
		return ed25519.PublicKey(raw), nil
	}
	if raw, err := hex.DecodeString(encoded); err == nil && len(raw) == ed25519.PublicKeySize {
		return ed25519.PublicKey(raw), nil
	}
	return nil, errors.New("commands: public key must be 32 bytes encoded as base64 or hex")
}

const devSeedLiteral = "samba-media-dev-command-signing-seed-v1"

// DevSigner returns the deterministic development signer. Production must
// configure COMMAND_SIGNING_KEY instead.
func DevSigner() *Signer {
	sum := sha256.Sum256([]byte(devSeedLiteral))
	s, err := NewSigner("dev-1", sum[:])
	if err != nil {
		panic(err)
	}
	return s
}

// DevPublicKey returns the public key matching DevSigner.
func DevPublicKey() ed25519.PublicKey { return DevSigner().PublicKey() }
