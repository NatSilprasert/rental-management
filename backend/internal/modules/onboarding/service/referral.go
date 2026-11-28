package service

import (
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/onboarding/entity"
	"rental-management/backend/internal/platform/apperr"
)

// newReferral validates a "how did you hear about us" answer.
func newReferral(userID uuid.UUID, source entity.Source, detail string) (*entity.Referral, error) {
	if !source.Valid() {
		return nil, apperr.Validation("Choose how you heard about us")
	}
	detail = strings.TrimSpace(detail)
	if source != entity.SourceOther {
		detail = ""
	}
	if utf8.RuneCountInString(detail) > entity.MaxDetailLength {
		return nil, apperr.Validation("Answer is too long")
	}
	return &entity.Referral{UserID: userID, Source: source, Detail: detail}, nil
}
