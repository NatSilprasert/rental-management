package rest

import (
	"time"

	userrest "rental-management/backend/internal/modules/user/adapter/rest"
	"rental-management/backend/internal/modules/workspace/entity"
)

// --- requests ---

type CreateWorkspaceRequest struct {
	Name string `json:"name" binding:"required,min=1,max=100" example:"บ้านสุขสันต์ คอนโด"`
} //	@name	CreateWorkspaceRequest

type UpdateWorkspaceRequest struct {
	Name string `json:"name" binding:"required,min=1,max=100"`
} //	@name	UpdateWorkspaceRequest

type UpdateMemberRequest struct {
	Role entity.Role `json:"role" binding:"required,oneof=admin manager staff viewer" enums:"admin,manager,staff,viewer"`
} //	@name	UpdateMemberRequest

type CreateInvitationRequest struct {
	Email string      `json:"email" binding:"required,email,max=254" example:"staff@example.com"`
	Role  entity.Role `json:"role" binding:"required,oneof=admin manager staff viewer" enums:"admin,manager,staff,viewer"`
} //	@name	CreateInvitationRequest

type UpdateInvitationRequest struct {
	Role entity.Role `json:"role" binding:"required,oneof=admin manager staff viewer" enums:"admin,manager,staff,viewer"`
} //	@name	UpdateInvitationRequest

// --- responses ---

type WorkspaceResponse struct {
	ID        string    `json:"id" binding:"required"`
	Name      string    `json:"name" binding:"required"`
	CreatedAt time.Time `json:"createdAt" binding:"required"`
} //	@name	Workspace

// MyWorkspaceResponse is a workspace as seen by the current user.
type MyWorkspaceResponse struct {
	WorkspaceResponse
	Role        entity.Role         `json:"role" binding:"required" enums:"owner,admin,manager,staff,viewer"`
	Permissions []entity.Permission `json:"permissions" binding:"required"`
} //	@name	MyWorkspace

type MemberResponse struct {
	User     userrest.UserResponse `json:"user" binding:"required"`
	Role     entity.Role           `json:"role" binding:"required" enums:"owner,admin,manager,staff,viewer"`
	JoinedAt time.Time             `json:"joinedAt" binding:"required"`
} //	@name	Member

type InvitationResponse struct {
	ID        string      `json:"id" binding:"required"`
	Email     string      `json:"email" binding:"required"`
	Role      entity.Role `json:"role" binding:"required" enums:"admin,manager,staff,viewer"`
	InvitedBy string      `json:"invitedBy" binding:"required"`
	ExpiresAt time.Time   `json:"expiresAt" binding:"required"`
	CreatedAt time.Time   `json:"createdAt" binding:"required"`
} //	@name	Invitation

// CreatedInvitationResponse includes the shareable link; it's only returned once.
type CreatedInvitationResponse struct {
	InvitationResponse
	InviteURL string `json:"inviteUrl" binding:"required"`
} //	@name	CreatedInvitation

// InvitationPreviewResponse is shown on the accept page.
type InvitationPreviewResponse struct {
	WorkspaceName string                  `json:"workspaceName" binding:"required"`
	Email         string                  `json:"email" binding:"required"`
	Role          entity.Role             `json:"role" binding:"required" enums:"admin,manager,staff,viewer"`
	InvitedBy     string                  `json:"invitedBy" binding:"required"`
	Status        entity.InvitationStatus `json:"status" binding:"required" enums:"pending,accepted,expired"`
	EmailMatches  bool                    `json:"emailMatches" binding:"required"`
} //	@name	InvitationPreview

// --- mappers ---

func toWorkspaceResponse(w *entity.Workspace) WorkspaceResponse {
	return WorkspaceResponse{ID: w.ID.String(), Name: w.Name, CreatedAt: w.CreatedAt}
}

func toMyWorkspaceResponse(m *entity.Member) MyWorkspaceResponse {
	return MyWorkspaceResponse{WorkspaceResponse: toWorkspaceResponse(&m.Workspace), Role: m.Role, Permissions: m.Role.Permissions()}
}

func toMemberResponse(m *entity.Member) MemberResponse {
	return MemberResponse{User: userrest.ToUserResponse(&m.User), Role: m.Role, JoinedAt: m.CreatedAt}
}

func toInvitationResponse(inv *entity.Invitation) InvitationResponse {
	invitedBy := inv.InvitedBy.Name
	if invitedBy == "" {
		invitedBy = inv.InvitedBy.Email
	}
	return InvitationResponse{
		ID: inv.ID.String(), Email: inv.Email, Role: inv.Role, InvitedBy: invitedBy,
		ExpiresAt: inv.ExpiresAt, CreatedAt: inv.CreatedAt,
	}
}

func mapSlice[T, R any](in []T, f func(*T) R) []R {
	out := make([]R, len(in))
	for i := range in {
		out[i] = f(&in[i])
	}
	return out
}
