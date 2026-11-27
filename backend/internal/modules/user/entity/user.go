// Package entity is the user domain model. It has no dependency on GORM or HTTP.
package entity

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID uuid.UUID
	// GoogleSub is the stable Google account ID ("sub" claim). Dev-login users
	// get "dev|<email>".
	GoogleSub string
	Email     string // always lower-case
	Name      string
	AvatarURL string
	CreatedAt time.Time
	UpdatedAt time.Time
}
