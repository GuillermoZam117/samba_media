package tenant

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

const testClientID = "11111111-1111-4111-8111-111111111111"
const testUserID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

func TestParseClientID(t *testing.T) {
	id, err := ParseClientID(testClientID)
	if err != nil {
		t.Fatalf("ParseClientID() error = %v", err)
	}
	if id.String() != testClientID {
		t.Errorf("ParseClientID() = %s, want %s", id, testClientID)
	}
}

func TestParseClientIDRejectsEmpty(t *testing.T) {
	for _, raw := range []string{"", "   "} {
		_, err := ParseClientID(raw)
		if !errors.Is(err, ErrEmptyClientID) {
			t.Errorf("ParseClientID(%q) error = %v, want ErrEmptyClientID", raw, err)
		}
	}
}

func TestParseClientIDRejectsInvalid(t *testing.T) {
	for _, raw := range []string{"not-a-uuid", uuid.Nil.String(), "1234"} {
		_, err := ParseClientID(raw)
		if !errors.Is(err, ErrInvalidClientID) {
			t.Errorf("ParseClientID(%q) error = %v, want ErrInvalidClientID", raw, err)
		}
	}
}

func TestParseUserID(t *testing.T) {
	id, err := ParseUserID(testUserID)
	if err != nil {
		t.Fatalf("ParseUserID() error = %v", err)
	}
	if id.String() != testUserID {
		t.Errorf("ParseUserID() = %s, want %s", id, testUserID)
	}
	if _, err := ParseUserID(""); !errors.Is(err, ErrEmptyUserID) {
		t.Errorf("ParseUserID(empty) error = %v, want ErrEmptyUserID", err)
	}
	if _, err := ParseUserID("bad"); !errors.Is(err, ErrInvalidUserID) {
		t.Errorf("ParseUserID(bad) error = %v, want ErrInvalidUserID", err)
	}
}

func TestParseContext(t *testing.T) {
	ctx, err := ParseContext(testClientID, "", false)
	if err != nil {
		t.Fatalf("ParseContext() error = %v", err)
	}
	if !ctx.HasClient() || ctx.HasUser() {
		t.Errorf("unexpected context flags: %+v", ctx)
	}

	ctx, err = ParseContext(testClientID, testUserID, true)
	if err != nil {
		t.Fatalf("ParseContext() error = %v", err)
	}
	if !ctx.HasClient() || !ctx.HasUser() || !ctx.PlatformAdmin {
		t.Errorf("unexpected context: %+v", ctx)
	}

	if _, err := ParseContext("", "", false); !errors.Is(err, ErrEmptyClientID) {
		t.Errorf("ParseContext(empty client) error = %v, want ErrEmptyClientID", err)
	}
	if _, err := ParseContext(testClientID, "bad", false); !errors.Is(err, ErrInvalidUserID) {
		t.Errorf("ParseContext(bad user) error = %v, want ErrInvalidUserID", err)
	}
}

func TestZeroContextHasNoIdentity(t *testing.T) {
	var ctx Context
	if ctx.HasClient() || ctx.HasUser() {
		t.Errorf("zero context should be empty: %+v", ctx)
	}
}
