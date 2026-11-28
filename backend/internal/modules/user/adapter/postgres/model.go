// Package postgres is the user module's database adapter. The GORM model and
// its mapping to the domain entity stay inside this package.
package postgres

import (
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/user/entity"
)

// User is the "users" table. Other modules' GORM models reference it for
// foreign keys and joins.
type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
	GoogleSub string    `gorm:"not null;uniqueIndex"`
	Email     string    `gorm:"not null;uniqueIndex"`
	Name      string    `gorm:"not null;default:''"`
	AvatarURL string    `gorm:"not null;default:''"`

	OnboardingCompletedAt *time.Time
}

func (u User) ToEntity() entity.User {
	return entity.User{
		ID: u.ID, GoogleSub: u.GoogleSub, Email: u.Email, Name: u.Name, AvatarURL: u.AvatarURL,
		CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt, OnboardedAt: u.OnboardingCompletedAt,
	}
}

func fromEntity(u *entity.User) User {
	return User{
		ID: u.ID, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
		GoogleSub: u.GoogleSub, Email: u.Email, Name: u.Name, AvatarURL: u.AvatarURL,
		OnboardingCompletedAt: u.OnboardedAt,
	}
}
