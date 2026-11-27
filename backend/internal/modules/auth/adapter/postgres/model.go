// Package postgres is the auth module's database adapter.
package postgres

import (
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/auth/entity"
	userpg "rental-management/backend/internal/modules/user/adapter/postgres"
)

// Session is the "sessions" table.
type Session struct {
	ID        uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time   `gorm:"not null"`
	UpdatedAt time.Time   `gorm:"not null"`
	UserID    uuid.UUID   `gorm:"type:uuid;not null;index"`
	User      userpg.User `gorm:"constraint:OnDelete:CASCADE"`
	TokenHash string      `gorm:"not null;uniqueIndex"`
	ExpiresAt time.Time   `gorm:"not null;index"`
	UserAgent string      `gorm:"not null;default:''"`
	IP        string      `gorm:"not null;default:''"`
}

func (s Session) toEntity() entity.Session {
	return entity.Session{
		ID: s.ID, UserID: s.UserID, User: s.User.ToEntity(), TokenHash: s.TokenHash,
		ExpiresAt: s.ExpiresAt, UserAgent: s.UserAgent, IP: s.IP,
	}
}

func fromEntity(s *entity.Session) Session {
	return Session{
		ID:     s.ID,
		UserID: s.UserID, TokenHash: s.TokenHash, ExpiresAt: s.ExpiresAt, UserAgent: s.UserAgent, IP: s.IP,
	}
}
