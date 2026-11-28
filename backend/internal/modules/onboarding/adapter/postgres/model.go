// Package postgres is the onboarding module's database adapter.
package postgres

import (
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/onboarding/entity"
	userpg "rental-management/backend/internal/modules/user/adapter/postgres"
)

// Referral is the "onboarding_referrals" table: at most one answer per user.
type Referral struct {
	UserID    uuid.UUID     `gorm:"type:uuid;primaryKey"`
	User      userpg.User   `gorm:"constraint:OnDelete:CASCADE"`
	Source    entity.Source `gorm:"type:text;not null"`
	Detail    string        `gorm:"not null;default:''"`
	CreatedAt time.Time     `gorm:"not null"`
	UpdatedAt time.Time     `gorm:"not null"`
}

func (Referral) TableName() string { return "onboarding_referrals" }

func fromEntity(r *entity.Referral) Referral {
	return Referral{UserID: r.UserID, Source: r.Source, Detail: r.Detail}
}
