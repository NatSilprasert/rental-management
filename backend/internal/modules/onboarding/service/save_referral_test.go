package service_test

import (
	"context"
	"strings"
	"testing"

	onboardingpg "rental-management/backend/internal/modules/onboarding/adapter/postgres"
	"rental-management/backend/internal/modules/onboarding/entity"
	"rental-management/backend/internal/modules/onboarding/service"
	userpg "rental-management/backend/internal/modules/user/adapter/postgres"
	userentity "rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/dbtest"
)

func TestSaveReferral(t *testing.T) {
	db := dbtest.New(t)
	ctx := context.Background()
	svc := service.New(onboardingpg.NewRepository(db))
	user, err := userpg.NewRepository(db).UpsertByGoogleSub(ctx, &userentity.User{GoogleSub: "sub|a", Email: "a@example.com", Name: "A"})
	if err != nil {
		t.Fatal(err)
	}
	stored := func(t *testing.T) []onboardingpg.Referral {
		t.Helper()
		var rows []onboardingpg.Referral
		if err := db.Find(&rows).Error; err != nil {
			t.Fatal(err)
		}
		return rows
	}

	t.Run("keeps free text only for other", func(t *testing.T) {
		if err := svc.SaveReferral(ctx, user.ID, entity.SourceLINE, "ignored"); err != nil {
			t.Fatal(err)
		}
		if rows := stored(t); len(rows) != 1 || rows[0].Source != entity.SourceLINE || rows[0].Detail != "" {
			t.Fatalf("stored = %+v", rows)
		}
	})
	t.Run("answering again replaces the answer", func(t *testing.T) {
		if err := svc.SaveReferral(ctx, user.ID, entity.SourceOther, "  งานแสดงสินค้า  "); err != nil {
			t.Fatal(err)
		}
		if rows := stored(t); len(rows) != 1 || rows[0].Source != entity.SourceOther || rows[0].Detail != "งานแสดงสินค้า" {
			t.Fatalf("stored = %+v", rows)
		}
	})
	t.Run("rejects unknown sources and long text", func(t *testing.T) {
		for _, err := range []error{
			svc.SaveReferral(ctx, user.ID, "billboard", ""),
			svc.SaveReferral(ctx, user.ID, entity.SourceOther, strings.Repeat("ก", entity.MaxDetailLength+1)),
		} {
			if apperr.KindOf(err) != apperr.KindValidation {
				t.Fatalf("expected validation error, got %v", err)
			}
		}
		if err := svc.SaveReferral(ctx, user.ID, entity.SourceOther, strings.Repeat("ก", entity.MaxDetailLength)); err != nil {
			t.Fatalf("200 Thai characters should fit: %v", err)
		}
	})
}
