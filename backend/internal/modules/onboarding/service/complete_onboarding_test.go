package service_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	onboardingpg "rental-management/backend/internal/modules/onboarding/adapter/postgres"
	"rental-management/backend/internal/modules/onboarding/entity"
	"rental-management/backend/internal/modules/onboarding/service"
	userpg "rental-management/backend/internal/modules/user/adapter/postgres"
	userentity "rental-management/backend/internal/modules/user/entity"
	workspacepg "rental-management/backend/internal/modules/workspace/adapter/postgres"
	workspaceentity "rental-management/backend/internal/modules/workspace/entity"
	workspaceservice "rental-management/backend/internal/modules/workspace/service"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/database"
	"rental-management/backend/internal/platform/dbtest"
)

type env struct {
	db         *gorm.DB
	svc        *service.Service
	users      *userpg.Repository
	workspaces *workspaceservice.Service
}

func setup(t *testing.T) env {
	db := dbtest.New(t)
	users, tx := userpg.NewRepository(db), database.NewTxManager(db)
	workspaces := workspaceservice.New(workspacepg.NewRepository(db), users, tx, 24*time.Hour)
	return env{
		db: db, users: users, workspaces: workspaces,
		svc: service.New(onboardingpg.NewRepository(db), users, workspaces, tx),
	}
}

func (e env) user(t *testing.T, email string) *userentity.User {
	t.Helper()
	u, err := e.users.UpsertByGoogleSub(context.Background(), &userentity.User{GoogleSub: "sub|" + email, Email: email, Name: email})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return u
}

// counts of what onboarding writes, to prove a failure leaves nothing behind.
func (e env) counts(t *testing.T) (workspaces, invitations, referrals int64) {
	t.Helper()
	for model, n := range map[any]*int64{
		&workspacepg.Workspace{}: &workspaces, &workspacepg.Invitation{}: &invitations, &onboardingpg.Referral{}: &referrals,
	} {
		if err := e.db.Model(model).Count(n).Error; err != nil {
			t.Fatal(err)
		}
	}
	return
}

func valid() entity.Setup {
	return entity.Setup{
		WorkspaceName: "  บ้านสุขสันต์  ",
		Invites:       []entity.Invite{{Email: "mate@example.com", Role: workspaceentity.RoleStaff}},
		Source:        entity.SourceLINE,
		SourceDetail:  "ignored",
	}
}

func TestCompleteOnboarding(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	owner := e.user(t, "owner@example.com")

	t.Run("a new user isn't registered", func(t *testing.T) {
		if owner.Onboarded() {
			t.Fatal("new user is already onboarded")
		}
	})

	t.Run("a failure leaves nothing behind", func(t *testing.T) {
		bad := map[string]func(*entity.Setup){
			"no name":   func(s *entity.Setup) { s.WorkspaceName = "  " },
			"no source": func(s *entity.Setup) { s.Source = "" },
			"invites yourself": func(s *entity.Setup) {
				s.Invites = append(s.Invites, entity.Invite{Email: owner.Email, Role: workspaceentity.RoleStaff})
			},
			"invites twice": func(s *entity.Setup) {
				s.Invites = append(s.Invites, entity.Invite{Email: "MATE@example.com", Role: workspaceentity.RoleViewer})
			},
			"grants owner": func(s *entity.Setup) { s.Invites[0].Role = workspaceentity.RoleOwner },
			"long detail": func(s *entity.Setup) {
				s.Source, s.SourceDetail = entity.SourceOther, strings.Repeat("ก", entity.MaxDetailLength+1)
			},
		}
		for name, change := range bad {
			in := valid()
			change(&in)
			if _, err := e.svc.CompleteOnboarding(ctx, owner.ID, in); err == nil {
				t.Fatalf("%s: expected an error", name)
			}
		}
		if w, i, r := e.counts(t); w+i+r != 0 {
			t.Fatalf("left behind: %d workspaces, %d invitations, %d referrals", w, i, r)
		}
		if u, _ := e.users.GetByID(ctx, owner.ID); u.Onboarded() {
			t.Fatal("marked onboarded after failing")
		}
	})

	t.Run("creates everything and registers the user", func(t *testing.T) {
		got, err := e.svc.CompleteOnboarding(ctx, owner.ID, valid())
		if err != nil {
			t.Fatal(err)
		}
		if got.Membership.Role != workspaceentity.RoleOwner || got.Membership.Workspace.Name != "บ้านสุขสันต์" || len(got.Invites) != 1 {
			t.Fatalf("result = %+v", got)
		}
		if _, _, err := e.workspaces.PreviewInvitation(ctx, got.Invites[0].Token); err != nil {
			t.Fatalf("invite link doesn't work: %v", err)
		}
		if w, i, r := e.counts(t); w != 1 || i != 1 || r != 1 {
			t.Fatalf("counts = %d, %d, %d", w, i, r)
		}
		if u, _ := e.users.GetByID(ctx, owner.ID); !u.Onboarded() {
			t.Fatal("not marked onboarded")
		}
	})

	t.Run("can't be done twice", func(t *testing.T) {
		_, err := e.svc.CompleteOnboarding(ctx, owner.ID, valid())
		if apperr.KindOf(err) != apperr.KindConflict {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("open again once they have no workspace", func(t *testing.T) {
		list, _ := e.workspaces.ListWorkspaces(ctx, owner.ID)
		if err := e.workspaces.DeleteWorkspace(ctx, list[0].WorkspaceID); err != nil {
			t.Fatal(err)
		}
		in := valid()
		in.Invites, in.Source, in.SourceDetail = nil, entity.SourceOther, "  งานแสดงสินค้า  "
		if _, err := e.svc.CompleteOnboarding(ctx, owner.ID, in); err != nil {
			t.Fatal(err)
		}
		var rows []onboardingpg.Referral
		e.db.Find(&rows)
		if len(rows) != 1 || rows[0].Source != entity.SourceOther || rows[0].Detail != "งานแสดงสินค้า" {
			t.Fatalf("referral should be replaced: %+v", rows)
		}
	})
}
