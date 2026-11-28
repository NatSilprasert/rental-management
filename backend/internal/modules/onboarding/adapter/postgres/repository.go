package postgres

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"rental-management/backend/internal/modules/onboarding/entity"
	"rental-management/backend/internal/modules/onboarding/port"
	"rental-management/backend/internal/platform/database"
)

type Repository struct{ db *gorm.DB }

var _ port.Repository = (*Repository)(nil)

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) SaveReferral(ctx context.Context, ref *entity.Referral) error {
	m := fromEntity(ref)
	err := database.Conn(ctx, r.db).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"source", "detail", "updated_at"}),
		}).
		Omit("User").
		Create(&m).Error
	return database.MapError("onboarding.SaveReferral", err)
}
