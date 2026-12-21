package store

import (
	"errors"
	"fmt"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestHashSecret(t *testing.T) {
	a := HashSecret("token-value")
	b := HashSecret("token-value")
	c := HashSecret("token-value-2")
	if a != b {
		t.Fatal("HashSecret is not deterministic")
	}
	if a == c {
		t.Fatal("HashSecret collides for different inputs")
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(a) {
		t.Fatalf("HashSecret = %q, want 64 lowercase hex chars (sha256)", a)
	}
	if a == "token-value" {
		t.Fatal("HashSecret returned plaintext")
	}
}

func TestPostgresErrorClassifiers(t *testing.T) {
	unique := &pgconn.PgError{Code: "23505", Message: "duplicate key"}
	rls := &pgconn.PgError{Code: "42501", Message: "new row violates row-level security policy"}
	other := &pgconn.PgError{Code: "23503", Message: "foreign key violation"}

	cases := []struct {
		name       string
		err        error
		wantUnique bool
		wantRLS    bool
	}{
		{"nil", nil, false, false},
		{"plain error", errors.New("boom"), false, false},
		{"unique direct", unique, true, false},
		{"unique wrapped", fmt.Errorf("insert: %w", unique), true, false},
		{"rls direct", rls, false, true},
		{"rls wrapped", fmt.Errorf("insert: %w", rls), false, true},
		{"other pg error", other, false, false},
		{"joined", errors.Join(errors.New("ctx"), unique), true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsUniqueViolation(tc.err); got != tc.wantUnique {
				t.Errorf("IsUniqueViolation = %v, want %v", got, tc.wantUnique)
			}
			if got := IsRLSViolation(tc.err); got != tc.wantRLS {
				t.Errorf("IsRLSViolation = %v, want %v", got, tc.wantRLS)
			}
		})
	}
}
