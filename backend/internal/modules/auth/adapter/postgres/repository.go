package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"rental-management/backend/internal/modules/auth/entity"
	"rental-management/backend/internal/modules/auth/port"
	"rental-management/backend/internal/platform/database"
)

type Repository struct {
	db *gorm.DB
}

var _ port.SessionRepository = (*Repository)(nil)

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, s *entity.Session) error {
	m := fromEntity(s)
	if err := database.Conn(ctx, r.db).Omit("User").Create(&m).Error; err != nil {
		return database.MapError("session.Create", err)
	}
	s.ID = m.ID
	return nil
}

func (r *Repository) FindActive(ctx context.Context, tokenHash string, now time.Time) (*entity.Session, error) {
	var m Session
	err := database.Conn(ctx, r.db).
		Joins("User").
		Where("sessions.token_hash = ? AND sessions.expires_at > ?", tokenHash, now).
		Take(&m).Error
	if err != nil {
		return nil, database.MapError("session.FindActive", err)
	}
	out := m.toEntity()
	return &out, nil
}

func (r *Repository) Extend(ctx context.Context, id uuid.UUID, expiresAt time.Time) error {
	err := database.Conn(ctx, r.db).Model(&Session{}).Where("id = ?", id).Update("expires_at", expiresAt).Error
	return database.MapError("session.Extend", err)
}

func (r *Repository) DeleteByHash(ctx context.Context, tokenHash string) error {
	err := database.Conn(ctx, r.db).Where("token_hash = ?", tokenHash).Delete(&Session{}).Error
	return database.MapError("session.DeleteByHash", err)
}

func (r *Repository) DeleteExpired(ctx context.Context, now time.Time) (int64, error) {
	res := database.Conn(ctx, r.db).Where("expires_at <= ?", now).Delete(&Session{})
	return res.RowsAffected, database.MapError("session.DeleteExpired", res.Error)
}
