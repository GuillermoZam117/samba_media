package store_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/sambamedia/samba-media/internal/store"
)

func TestUserSummaryConversion(t *testing.T) {
	u := store.User{
		ID:              uuid.New(),
		Email:           "a@b.test",
		DisplayName:     "A",
		Status:          "active",
		IsPlatformAdmin: false,
		MFAEnabled:      false,
	}
	sum := u.Summary()
	if sum.Email != "a@b.test" || sum.DisplayName != "A" || sum.Status != "active" || sum.IsPlatformAdmin || sum.MFAEnabled {
		t.Fatalf("Summary = %+v", sum)
	}
}
