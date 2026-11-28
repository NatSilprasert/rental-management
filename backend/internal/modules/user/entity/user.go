// Package entity is the user domain model. It has no dependency on GORM or HTTP.
package entity

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID uuid.UUID
	// GoogleSub is the stable Google account ID ("sub" claim).
	GoogleSub string
	Email     string // always lower-case
	Name      string
	AvatarURL string
	// OnboardedAt is the registration status: nil until the user finishes
	// onboarding or accepts an invitation.
	OnboardedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (u *User) Onboarded() bool { return u.OnboardedAt != nil }
