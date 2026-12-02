package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/platform/apperr"
)

func (s *Service) CreateIntent(ctx context.Context, workspaceID uuid.UUID, d entity.IntentDetails) (*entity.Intent, error) {
	if err := d.Normalize(); err != nil {
		return nil, err
	}
	var created *entity.Intent
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.repo.LockWorkspace(ctx, workspaceID); err != nil {
			return err
		}
		existing, err := s.repo.ListIntents(ctx, workspaceID)
		if err != nil {
			return err
		}
		if len(existing) >= entity.MaxIntents {
			return apperr.Validation("A chatbot can have up to 50 custom replies")
		}
		id := uuid.New()
		key := "reply_" + strings.ReplaceAll(id.String(), "-", "")[:12]
		created, err = explainConflict(s.repo.CreateIntent(ctx, &entity.Intent{ID: id, WorkspaceID: workspaceID, Key: key, IntentDetails: d}))
		return err
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}
