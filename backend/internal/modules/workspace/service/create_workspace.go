package service

import (
	"context"
	"strings"

	userentity "rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/modules/workspace/entity"
)

// CreateWorkspace makes a workspace and its owner membership atomically.
func (s *Service) CreateWorkspace(ctx context.Context, owner *userentity.User, name string) (*entity.Member, error) {
	w := &entity.Workspace{Name: strings.TrimSpace(name), OwnerID: owner.ID}
	m := &entity.Member{UserID: owner.ID, Role: entity.RoleOwner}
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, w); err != nil {
			return err
		}
		m.WorkspaceID = w.ID
		return s.repo.AddMember(ctx, m)
	})
	if err != nil {
		return nil, err
	}
	m.Workspace = *w
	return m, nil
}
