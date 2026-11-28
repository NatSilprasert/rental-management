package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/onboarding/entity"
	"rental-management/backend/internal/platform/apperr"
)

// SaveReferral records how the user heard about the product. Answering again
// replaces the earlier answer.
func (s *Service) SaveReferral(ctx context.Context, userID uuid.UUID, source entity.Source, detail string) error {
	if !source.Valid() {
		return apperr.Validation("Invalid source")
	}
	detail = strings.TrimSpace(detail)
	if source != entity.SourceOther {
		detail = ""
	}
	if utf8.RuneCountInString(detail) > entity.MaxDetailLength {
		return apperr.Validation("Answer is too long")
	}
	return s.repo.SaveReferral(ctx, &entity.Referral{UserID: userID, Source: source, Detail: detail})
}
