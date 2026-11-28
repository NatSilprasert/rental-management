package service

import (
	"context"
	"strings"

	userentity "rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/modules/workspace/entity"
)

// CreateWorkspace makes a workspace and its owner membership atomically.
func (s *Service) CreateWorkspace(ctx context.Context, owner *userentity.User, name string) (*entity.Member, error) {
	var membership *entity.Member
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		w, err := s.repo.Create(ctx, &entity.Workspace{Name: strings.TrimSpace(name), OwnerID: owner.ID})
		if err != nil {
			return err
		}
		membership, err = s.repo.AddMember(ctx, &entity.Member{WorkspaceID: w.ID, UserID: owner.ID, Role: entity.RoleOwner})
		return err
	})
	if err != nil {
		return nil, err
	}
	return membership, nil
}
