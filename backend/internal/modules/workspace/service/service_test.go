package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	userpg "rental-management/backend/internal/modules/user/adapter/postgres"
	userentity "rental-management/backend/internal/modules/user/entity"
	workspacepg "rental-management/backend/internal/modules/workspace/adapter/postgres"
	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/modules/workspace/service"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/database"
	"rental-management/backend/internal/platform/dbtest"
)

type env struct {
	svc   *service.Service
	users *userpg.Repository
}

func setup(t *testing.T) env {
	db := dbtest.New(t)
	return env{
		svc:   service.New(workspacepg.NewRepository(db), userpg.NewRepository(db), database.NewTxManager(db), 24*time.Hour),
		users: userpg.NewRepository(db),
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

// join invites email with role (by actor) and accepts it as u.
func (e env) join(t *testing.T, actor *entity.Member, u *userentity.User, role entity.Role) *entity.Member {
	t.Helper()
	ctx := context.Background()
	raw, _, err := e.svc.CreateInvitation(ctx, actor, u.Email, role)
	if err != nil {
		t.Fatalf("invite %s as %s: %v", u.Email, role, err)
	}
	m, err := e.svc.AcceptInvitation(ctx, raw, u)
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	return m
}

func wantKind(t *testing.T, err error, kind apperr.Kind) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s error, got nil", kind)
	}
	if got := apperr.KindOf(err); got != kind {
		t.Fatalf("expected %s error, got %s (%v)", kind, got, err)
	}
}

func TestCreateMakesOwner(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	alice := e.user(t, "alice@example.com")

	m, err := e.svc.CreateWorkspace(ctx, alice, "  Hotel A  ")
	if err != nil {
		t.Fatal(err)
	}
	if m.Role != entity.RoleOwner || m.Workspace.Name != "Hotel A" {
		t.Fatalf("got role=%s name=%q", m.Role, m.Workspace.Name)
	}

	list, err := e.svc.ListWorkspaces(ctx, alice.ID)
	if err != nil || len(list) != 1 || list[0].Workspace.ID != m.WorkspaceID {
		t.Fatalf("ListForUser = %+v, %v", list, err)
	}
}

func TestTenantIsolation(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	alice, bob := e.user(t, "alice@example.com"), e.user(t, "bob@example.com")

	a, _ := e.svc.CreateWorkspace(ctx, alice, "Alice's")
	if _, err := e.svc.CreateWorkspace(ctx, bob, "Bob's"); err != nil {
		t.Fatal(err)
	}

	_, err := e.svc.GetMembership(ctx, a.WorkspaceID, bob.ID)
	wantKind(t, err, apperr.KindNotFound)

	bobs, _ := e.svc.ListWorkspaces(ctx, bob.ID)
	if len(bobs) != 1 || bobs[0].Workspace.Name != "Bob's" {
		t.Fatalf("bob sees %+v", bobs)
	}
}

func TestDeletedWorkspaceIsHidden(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	alice := e.user(t, "alice@example.com")
	m, _ := e.svc.CreateWorkspace(ctx, alice, "Old")

	if err := e.svc.DeleteWorkspace(ctx, m.WorkspaceID); err != nil {
		t.Fatal(err)
	}
	_, err := e.svc.GetMembership(ctx, m.WorkspaceID, alice.ID)
	wantKind(t, err, apperr.KindNotFound)
	if list, _ := e.svc.ListWorkspaces(ctx, alice.ID); len(list) != 0 {
		t.Fatalf("deleted workspace still listed: %+v", list)
	}
}

func TestInvitationFlow(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	owner := e.user(t, "owner@example.com")
	staff := e.user(t, "Staff@Example.com")
	stranger := e.user(t, "stranger@example.com")
	om, _ := e.svc.CreateWorkspace(ctx, owner, "Apartment C")

	raw, inv, err := e.svc.CreateInvitation(ctx, om, "STAFF@example.com", entity.RoleStaff)
	if err != nil {
		t.Fatal(err)
	}
	if inv.Email != "staff@example.com" {
		t.Fatalf("email not normalised: %q", inv.Email)
	}

	t.Run("wrong account can't accept", func(t *testing.T) {
		_, err := e.svc.AcceptInvitation(ctx, raw, stranger)
		wantKind(t, err, apperr.KindForbidden)
	})

	t.Run("invited account accepts once", func(t *testing.T) {
		m, err := e.svc.AcceptInvitation(ctx, raw, staff)
		if err != nil {
			t.Fatal(err)
		}
		if m.Role != entity.RoleStaff {
			t.Fatalf("role = %s", m.Role)
		}
		if u, err := e.users.GetByID(ctx, staff.ID); err != nil || !u.Onboarded() {
			t.Fatalf("accepting should complete registration: %+v, %v", u, err)
		}
		_, err = e.svc.AcceptInvitation(ctx, raw, staff)
		wantKind(t, err, apperr.KindConflict)
	})

	t.Run("can't invite an existing member", func(t *testing.T) {
		_, _, err := e.svc.CreateInvitation(ctx, om, staff.Email, entity.RoleViewer)
		wantKind(t, err, apperr.KindConflict)
	})

	t.Run("unknown token", func(t *testing.T) {
		_, err := e.svc.AcceptInvitation(ctx, "nope", staff)
		wantKind(t, err, apperr.KindNotFound)
	})

	t.Run("re-invite replaces pending invite", func(t *testing.T) {
		old, _, _ := e.svc.CreateInvitation(ctx, om, "new@example.com", entity.RoleViewer)
		if _, _, err := e.svc.CreateInvitation(ctx, om, "new@example.com", entity.RoleManager); err != nil {
			t.Fatal(err)
		}
		pending, _ := e.svc.ListInvitations(ctx, om.WorkspaceID)
		if len(pending) != 1 || pending[0].Role != entity.RoleManager {
			t.Fatalf("pending = %+v", pending)
		}
		_, _, err := e.svc.PreviewInvitation(ctx, old)
		wantKind(t, err, apperr.KindNotFound)
	})
}

func TestRoleRules(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	owner := e.user(t, "owner@example.com")
	om, _ := e.svc.CreateWorkspace(ctx, owner, "Hotel B")

	admin := e.join(t, om, e.user(t, "admin@example.com"), entity.RoleAdmin)
	admin2 := e.join(t, om, e.user(t, "admin2@example.com"), entity.RoleAdmin)
	staff := e.join(t, om, e.user(t, "staff@example.com"), entity.RoleStaff)

	t.Run("admin can promote staff to manager", func(t *testing.T) {
		m, err := e.svc.ChangeMemberRole(ctx, admin, staff.UserID, entity.RoleManager)
		if err != nil || m.Role != entity.RoleManager {
			t.Fatalf("got %+v, %v", m, err)
		}
	})
	t.Run("admin can't make another admin or touch a peer", func(t *testing.T) {
		_, err := e.svc.ChangeMemberRole(ctx, admin, staff.UserID, entity.RoleAdmin)
		wantKind(t, err, apperr.KindForbidden)
		_, err = e.svc.ChangeMemberRole(ctx, admin, admin2.UserID, entity.RoleViewer)
		wantKind(t, err, apperr.KindForbidden)
	})
	t.Run("nobody can grant owner", func(t *testing.T) {
		_, err := e.svc.ChangeMemberRole(ctx, om, admin.UserID, entity.RoleOwner)
		wantKind(t, err, apperr.KindValidation)
	})
	t.Run("admin can't invite an admin", func(t *testing.T) {
		_, _, err := e.svc.CreateInvitation(ctx, admin, "x@example.com", entity.RoleAdmin)
		wantKind(t, err, apperr.KindForbidden)
	})
	t.Run("owner can't leave or be removed", func(t *testing.T) {
		wantKind(t, e.svc.RemoveMember(ctx, om, om.UserID), apperr.KindForbidden)
		wantKind(t, e.svc.RemoveMember(ctx, admin, om.UserID), apperr.KindForbidden)
	})
	t.Run("staff can leave", func(t *testing.T) {
		// staff was promoted to manager above; reload so the actor's role is current.
		cur, _ := e.svc.GetMembership(ctx, om.WorkspaceID, staff.UserID)
		if err := e.svc.RemoveMember(ctx, cur, cur.UserID); err != nil {
			t.Fatal(err)
		}
		_, err := e.svc.GetMembership(ctx, om.WorkspaceID, staff.UserID)
		if !errors.Is(err, apperr.ErrNotFound) {
			t.Fatalf("still a member: %v", err)
		}
	})
	t.Run("owner removes admin", func(t *testing.T) {
		if err := e.svc.RemoveMember(ctx, om, admin2.UserID); err != nil {
			t.Fatal(err)
		}
	})
}

func TestChangeInvitationRole(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	om, _ := e.svc.CreateWorkspace(ctx, e.user(t, "owner@example.com"), "Hotel C")
	admin := e.join(t, om, e.user(t, "admin@example.com"), entity.RoleAdmin)
	invitee := e.user(t, "invitee@example.com")
	raw, inv, err := e.svc.CreateInvitation(ctx, om, invitee.Email, entity.RoleViewer)
	if err != nil {
		t.Fatal(err)
	}
	_, adminInv, err := e.svc.CreateInvitation(ctx, om, "second-admin@example.com", entity.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("admin can change a lower role", func(t *testing.T) {
		got, err := e.svc.ChangeInvitationRole(ctx, admin, inv.ID, entity.RoleManager)
		if err != nil || got.Role != entity.RoleManager || got.InvitedBy.Email != "owner@example.com" {
			t.Fatalf("got %+v, %v", got, err)
		}
	})
	t.Run("admin can't grant admin or touch an admin invite", func(t *testing.T) {
		_, err := e.svc.ChangeInvitationRole(ctx, admin, inv.ID, entity.RoleAdmin)
		wantKind(t, err, apperr.KindForbidden)
		_, err = e.svc.ChangeInvitationRole(ctx, admin, adminInv.ID, entity.RoleViewer)
		wantKind(t, err, apperr.KindForbidden)
	})
	t.Run("nobody can grant owner", func(t *testing.T) {
		_, err := e.svc.ChangeInvitationRole(ctx, om, inv.ID, entity.RoleOwner)
		wantKind(t, err, apperr.KindValidation)
	})
	t.Run("another workspace can't reach it", func(t *testing.T) {
		other, _ := e.svc.CreateWorkspace(ctx, e.user(t, "other@example.com"), "Elsewhere")
		_, err := e.svc.ChangeInvitationRole(ctx, other, inv.ID, entity.RoleStaff)
		wantKind(t, err, apperr.KindNotFound)
	})
	t.Run("the same link joins with the new role, then it's final", func(t *testing.T) {
		m, err := e.svc.AcceptInvitation(ctx, raw, invitee)
		if err != nil || m.Role != entity.RoleManager {
			t.Fatalf("got %+v, %v", m, err)
		}
		_, err = e.svc.ChangeInvitationRole(ctx, om, inv.ID, entity.RoleStaff)
		wantKind(t, err, apperr.KindNotFound)
	})
}

func TestWritesReturnCompleteEntities(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	owner := e.user(t, "owner@example.com")

	om, err := e.svc.CreateWorkspace(ctx, owner, "Hotel D")
	if err != nil || om.Workspace.Name != "Hotel D" || om.User.Email != owner.Email || om.CreatedAt.IsZero() {
		t.Fatalf("create workspace = %+v, %v", om, err)
	}
	_, inv, err := e.svc.CreateInvitation(ctx, om, "a@example.com", entity.RoleViewer)
	if err != nil || inv.InvitedBy.Email != owner.Email || inv.Workspace.Name != "Hotel D" || inv.CreatedAt.IsZero() {
		t.Fatalf("create invitation = %+v, %v", inv, err)
	}
	renamed, err := e.svc.RenameWorkspace(ctx, om, "  Hotel E  ")
	if err != nil || renamed.Workspace.Name != "Hotel E" || renamed.Role != entity.RoleOwner {
		t.Fatalf("rename = %+v, %v", renamed, err)
	}
	staff := e.user(t, "staff@example.com")
	joined := e.join(t, om, staff, entity.RoleStaff)
	if joined.Workspace.Name != "Hotel E" || joined.User.Email != staff.Email {
		t.Fatalf("accept = %+v", joined)
	}
	changed, err := e.svc.ChangeMemberRole(ctx, om, staff.ID, entity.RoleManager)
	if err != nil || changed.Role != entity.RoleManager || changed.User.Email != staff.Email || changed.Workspace.Name != "Hotel E" {
		t.Fatalf("change role = %+v, %v", changed, err)
	}
}
