package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/modules/workspace/port"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/database"
)

type Repository struct {
	db *gorm.DB
}

var _ port.Repository = (*Repository)(nil)

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) conn(ctx context.Context) *gorm.DB { return database.Conn(ctx, r.db) }

// --- workspaces ---

func (r *Repository) Create(ctx context.Context, w *entity.Workspace) (*entity.Workspace, error) {
	m := fromWorkspace(w)
	if err := r.conn(ctx).Omit("Owner").Create(&m).Error; err != nil {
		return nil, database.MapError("workspace.Create", err)
	}
	out := m.toEntity()
	return &out, nil
}

func (r *Repository) UpdateName(ctx context.Context, id uuid.UUID, name string) error {
	res := r.conn(ctx).Model(&Workspace{}).Where("id = ?", id).Update("name", name)
	return requireRow("workspace.UpdateName", res)
}

func (r *Repository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return requireRow("workspace.SoftDelete", r.conn(ctx).Delete(&Workspace{}, "id = ?", id))
}

// --- members ---

func (r *Repository) AddMember(ctx context.Context, member *entity.Member) (*entity.Member, error) {
	m := fromMember(member)
	if err := r.conn(ctx).Omit("Workspace", "User").Create(&m).Error; err != nil {
		return nil, database.MapError("workspace.AddMember", err)
	}
	return r.loadMember(ctx, m.WorkspaceID, m.UserID)
}

func (r *Repository) ListForUser(ctx context.Context, userID uuid.UUID) ([]entity.Member, error) {
	var ms []Member
	err := r.conn(ctx).
		InnerJoins("Workspace").
		Where("workspace_members.user_id = ?", userID).
		Order(`"Workspace"."name"`).
		Find(&ms).Error
	if err != nil {
		return nil, database.MapError("workspace.ListForUser", err)
	}
	return toEntities[Member, entity.Member](ms), nil
}

func (r *Repository) GetMembership(ctx context.Context, workspaceID, userID uuid.UUID) (*entity.Member, error) {
	var m Member
	err := r.conn(ctx).
		InnerJoins("Workspace").
		Where("workspace_members.workspace_id = ? AND workspace_members.user_id = ?", workspaceID, userID).
		Take(&m).Error
	if err != nil {
		return nil, database.MapError("workspace.GetMembership", err)
	}
	out := m.toEntity()
	return &out, nil
}

func (r *Repository) ListMembers(ctx context.Context, workspaceID uuid.UUID) ([]entity.Member, error) {
	var ms []Member
	err := r.conn(ctx).
		Joins("User").
		Scopes(scopeMembers(workspaceID)).
		Order("workspace_members.created_at").
		Find(&ms).Error
	if err != nil {
		return nil, database.MapError("workspace.ListMembers", err)
	}
	return toEntities[Member, entity.Member](ms), nil
}

func (r *Repository) GetMember(ctx context.Context, workspaceID, userID uuid.UUID) (*entity.Member, error) {
	var m Member
	err := r.conn(ctx).
		Joins("User").
		Scopes(scopeMembers(workspaceID)).
		Where("workspace_members.user_id = ?", userID).
		Take(&m).Error
	if err != nil {
		return nil, database.MapError("workspace.GetMember", err)
	}
	out := m.toEntity()
	return &out, nil
}

func (r *Repository) UpdateMemberRole(ctx context.Context, workspaceID, userID uuid.UUID, role entity.Role) (*entity.Member, error) {
	res := r.conn(ctx).Model(&Member{}).
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
		Update("role", role)
	if err := requireRow("workspace.UpdateMemberRole", res); err != nil {
		return nil, err
	}
	return r.loadMember(ctx, workspaceID, userID)
}

// loadMember reads a membership with everything attached to it.
func (r *Repository) loadMember(ctx context.Context, workspaceID, userID uuid.UUID) (*entity.Member, error) {
	var m Member
	err := r.conn(ctx).
		InnerJoins("Workspace").
		Joins("User").
		Where("workspace_members.workspace_id = ? AND workspace_members.user_id = ?", workspaceID, userID).
		Take(&m).Error
	if err != nil {
		return nil, database.MapError("workspace.loadMember", err)
	}
	out := m.toEntity()
	return &out, nil
}

func (r *Repository) DeleteMember(ctx context.Context, workspaceID, userID uuid.UUID) error {
	res := r.conn(ctx).Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Delete(&Member{})
	return requireRow("workspace.DeleteMember", res)
}

func (r *Repository) IsMemberByEmail(ctx context.Context, workspaceID uuid.UUID, email string) (bool, error) {
	var n int64
	err := r.conn(ctx).Model(&Member{}).
		Joins("User").
		Where("workspace_members.workspace_id = ? AND \"User\".email = ?", workspaceID, email).
		Count(&n).Error
	return n > 0, database.MapError("workspace.IsMemberByEmail", err)
}

// --- invitations ---

func (r *Repository) CreateInvitation(ctx context.Context, inv *entity.Invitation) (*entity.Invitation, error) {
	m := fromInvitation(inv)
	if err := r.conn(ctx).Omit("Workspace", "InvitedBy").Create(&m).Error; err != nil {
		return nil, database.MapError("workspace.CreateInvitation", err)
	}
	return r.loadInvitation(ctx, m.ID)
}

// loadInvitation reads an invitation with everything attached to it.
func (r *Repository) loadInvitation(ctx context.Context, id uuid.UUID) (*entity.Invitation, error) {
	var m Invitation
	err := r.conn(ctx).
		InnerJoins("Workspace").
		Joins("InvitedBy").
		Where("workspace_invitations.id = ?", id).
		Take(&m).Error
	if err != nil {
		return nil, database.MapError("workspace.loadInvitation", err)
	}
	out := m.toEntity()
	return &out, nil
}

func (r *Repository) ListPendingInvitations(ctx context.Context, workspaceID uuid.UUID, now time.Time) ([]entity.Invitation, error) {
	var invs []Invitation
	err := r.conn(ctx).
		Joins("InvitedBy").
		Where("workspace_invitations.workspace_id = ? AND workspace_invitations.accepted_at IS NULL AND workspace_invitations.expires_at > ?", workspaceID, now).
		Order("workspace_invitations.created_at DESC").
		Find(&invs).Error
	if err != nil {
		return nil, database.MapError("workspace.ListPendingInvitations", err)
	}
	return toEntities[Invitation, entity.Invitation](invs), nil
}

// DeletePendingByEmail removes earlier pending invites so re-inviting replaces them.
func (r *Repository) DeletePendingByEmail(ctx context.Context, workspaceID uuid.UUID, email string) error {
	err := r.conn(ctx).
		Where("workspace_id = ? AND email = ? AND accepted_at IS NULL", workspaceID, email).
		Delete(&Invitation{}).Error
	return database.MapError("workspace.DeletePendingByEmail", err)
}

func (r *Repository) GetInvitationByHash(ctx context.Context, tokenHash string) (*entity.Invitation, error) {
	var m Invitation
	err := r.conn(ctx).
		InnerJoins("Workspace").
		Joins("InvitedBy").
		Where("workspace_invitations.token_hash = ?", tokenHash).
		Take(&m).Error
	if err != nil {
		return nil, database.MapError("workspace.GetInvitationByHash", err)
	}
	out := m.toEntity()
	return &out, nil
}

func (r *Repository) GetPendingInvitation(ctx context.Context, workspaceID, id uuid.UUID, now time.Time) (*entity.Invitation, error) {
	var m Invitation
	err := r.conn(ctx).
		Joins("InvitedBy").
		Where("workspace_invitations.workspace_id = ? AND workspace_invitations.id = ? AND workspace_invitations.accepted_at IS NULL AND workspace_invitations.expires_at > ?", workspaceID, id, now).
		Take(&m).Error
	if err != nil {
		return nil, database.MapError("workspace.GetPendingInvitation", err)
	}
	out := m.toEntity()
	return &out, nil
}

func (r *Repository) UpdateInvitationRole(ctx context.Context, workspaceID, id uuid.UUID, role entity.Role) (*entity.Invitation, error) {
	res := r.conn(ctx).Model(&Invitation{}).
		Where("workspace_id = ? AND id = ? AND accepted_at IS NULL", workspaceID, id).
		Update("role", role)
	if err := requireRow("workspace.UpdateInvitationRole", res); err != nil {
		return nil, err
	}
	return r.loadInvitation(ctx, id)
}

func (r *Repository) DeleteInvitation(ctx context.Context, workspaceID, id uuid.UUID) error {
	res := r.conn(ctx).
		Where("workspace_id = ? AND id = ? AND accepted_at IS NULL", workspaceID, id).
		Delete(&Invitation{})
	return requireRow("workspace.DeleteInvitation", res)
}

// MarkAccepted is conditional on the invite still being unaccepted, so two
// concurrent accepts can't both succeed.
func (r *Repository) MarkAccepted(ctx context.Context, id, userID uuid.UUID, at time.Time) error {
	res := r.conn(ctx).Model(&Invitation{}).
		Where("id = ? AND accepted_at IS NULL", id).
		Updates(map[string]any{"accepted_at": at, "accepted_by_id": userID})
	if res.Error == nil && res.RowsAffected == 0 {
		return apperr.Conflict("This invitation has already been used")
	}
	return database.MapError("workspace.MarkAccepted", res.Error)
}

func scopeMembers(workspaceID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB { return db.Where("workspace_members.workspace_id = ?", workspaceID) }
}

// requireRow turns "0 rows affected" into NotFound for update/delete-by-id.
func requireRow(op string, res *gorm.DB) error {
	if res.Error != nil {
		return database.MapError(op, res.Error)
	}
	if res.RowsAffected == 0 {
		return database.MapError(op, gorm.ErrRecordNotFound)
	}
	return nil
}
