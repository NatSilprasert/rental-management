package port

import (
	"context"

	"rental-management/backend/internal/modules/onboarding/entity"
)

type Repository interface {
	// SaveReferral stores the user's answer, replacing any earlier one.
	SaveReferral(ctx context.Context, r *entity.Referral) error
}
