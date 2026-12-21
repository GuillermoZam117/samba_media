package seed

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()
	if opts.Password != DefaultPassword || len(opts.Password) < 8 {
		t.Fatalf("default password = %q", opts.Password)
	}
	if opts.AdminMFASecret != DefaultAdminMFASecret || opts.AdminAMFASecret != DefaultAdminAMFASecret {
		t.Fatalf("default MFA secrets not applied: %+v", opts)
	}
	if opts.AdminMFASecret == opts.AdminAMFASecret {
		t.Fatal("admin and admin-a must not share a TOTP secret")
	}
}

func TestOptionsFromEnv(t *testing.T) {
	t.Setenv("SEED_PASSWORD", "EnvPassword123!")
	t.Setenv("SEED_ADMIN_MFA_SECRET", "JBSWY3DPEHPK3PXP")
	t.Setenv("SEED_ADMIN_A_MFA_SECRET", "KRSXG5CTMVRXEZLUKRSXG5CTMVRXEZLU")
	opts := OptionsFromEnv()
	if opts.Password != "EnvPassword123!" || opts.AdminMFASecret != "JBSWY3DPEHPK3PXP" || opts.AdminAMFASecret != "KRSXG5CTMVRXEZLUKRSXG5CTMVRXEZLU" {
		t.Fatalf("OptionsFromEnv = %+v", opts)
	}
}

func TestApplyRejectsUnsafeInputsBeforeConnecting(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	t.Run("production env", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		_, err := Apply(ctx, "postgres://invalid:invalid@127.0.0.1:1/nope", DefaultOptions())
		if err == nil || !strings.Contains(err.Error(), "production") {
			t.Fatalf("Apply(APP_ENV=production) error = %v, want production refusal", err)
		}
	})

	t.Run("short password", func(t *testing.T) {
		t.Setenv("APP_ENV", "test")
		opts := DefaultOptions()
		opts.Password = "short"
		_, err := Apply(ctx, "postgres://invalid:invalid@127.0.0.1:1/nope", opts)
		if err == nil || !strings.Contains(err.Error(), "at least 8") {
			t.Fatalf("Apply(short password) error = %v, want password length error", err)
		}
	})

	t.Run("invalid TOTP secret", func(t *testing.T) {
		t.Setenv("APP_ENV", "test")
		opts := DefaultOptions()
		opts.AdminMFASecret = "not-base32-!!!"
		_, err := Apply(ctx, "postgres://invalid:invalid@127.0.0.1:1/nope", opts)
		if err == nil || !strings.Contains(err.Error(), "invalid admin TOTP secret") {
			t.Fatalf("Apply(invalid TOTP) error = %v, want TOTP error", err)
		}
	})

	t.Run("invalid admin-a TOTP secret", func(t *testing.T) {
		t.Setenv("APP_ENV", "test")
		opts := DefaultOptions()
		opts.AdminAMFASecret = "not-base32-!!!"
		_, err := Apply(ctx, "postgres://invalid:invalid@127.0.0.1:1/nope", opts)
		if err == nil || !strings.Contains(err.Error(), "invalid admin-a TOTP secret") {
			t.Fatalf("Apply(invalid admin-a TOTP) error = %v, want TOTP error", err)
		}
	})
}
