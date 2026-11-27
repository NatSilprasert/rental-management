package postgres

import (
	"rental-management/backend/internal/modules/workspace/entity"
)

func (w Workspace) toEntity() entity.Workspace {
	return entity.Workspace{ID: w.ID, Name: w.Name, OwnerID: w.OwnerID, CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt}
}

func fromWorkspace(w *entity.Workspace) Workspace {
	return Workspace{ID: w.ID, Name: w.Name, OwnerID: w.OwnerID}
}

func (m Member) toEntity() entity.Member {
	return entity.Member{
		WorkspaceID: m.WorkspaceID, UserID: m.UserID, Role: m.Role,
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
		Workspace: m.Workspace.toEntity(), User: m.User.ToEntity(),
	}
}

func fromMember(m *entity.Member) Member {
	return Member{WorkspaceID: m.WorkspaceID, UserID: m.UserID, Role: m.Role}
}

func (i Invitation) toEntity() entity.Invitation {
	return entity.Invitation{
		ID: i.ID, WorkspaceID: i.WorkspaceID, Email: i.Email, Role: i.Role, TokenHash: i.TokenHash,
		InvitedByID: i.InvitedByID, ExpiresAt: i.ExpiresAt, AcceptedAt: i.AcceptedAt,
		AcceptedByID: i.AcceptedByID, CreatedAt: i.CreatedAt,
		Workspace: i.Workspace.toEntity(), InvitedBy: i.InvitedBy.ToEntity(),
	}
}

func fromInvitation(i *entity.Invitation) Invitation {
	return Invitation{
		ID:          i.ID,
		WorkspaceID: i.WorkspaceID, Email: i.Email, Role: i.Role, TokenHash: i.TokenHash,
		InvitedByID: i.InvitedByID, ExpiresAt: i.ExpiresAt,
		AcceptedAt: i.AcceptedAt, AcceptedByID: i.AcceptedByID,
	}
}

func toEntities[M interface{ toEntity() E }, E any](models []M) []E {
	out := make([]E, len(models))
	for i, m := range models {
		out[i] = m.toEntity()
	}
	return out
}
