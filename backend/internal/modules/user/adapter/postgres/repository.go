package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/platform/database"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

// UpsertByGoogleSub inserts the user or refreshes email/name/avatar if the
// Google account already exists, then returns the stored row.
func (r *Repository) UpsertByGoogleSub(ctx context.Context, u *entity.User) (*entity.User, error) {
	m := fromEntity(u)
	m.Email = strings.ToLower(m.Email)
	conn := database.Conn(ctx, r.db)
	err := conn.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "google_sub"}},
		DoUpdates: clause.AssignmentColumns([]string{"email", "name", "avatar_url", "updated_at"}),
	}).Create(&m).Error
	if err != nil {
		return nil, database.MapError("user.UpsertByGoogleSub", err)
	}

	// On conflict m still holds the new timestamps, so read the stored row.
	var stored User
	if err := conn.Where("google_sub = ?", u.GoogleSub).Take(&stored).Error; err != nil {
		return nil, database.MapError("user.UpsertByGoogleSub", err)
	}
	out := stored.ToEntity()
	return &out, nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	var m User
	if err := database.Conn(ctx, r.db).Take(&m, "id = ?", id).Error; err != nil {
		return nil, database.MapError("user.GetByID", err)
	}
	out := m.ToEntity()
	return &out, nil
}

// LockByID reads the user and holds the row until the surrounding transaction
// ends, so two requests for the same user run one after the other.
func (r *Repository) LockByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	var m User
	err := database.Conn(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).Take(&m, "id = ?", id).Error
	if err != nil {
		return nil, database.MapError("user.LockByID", err)
	}
	out := m.ToEntity()
	return &out, nil
}

// MarkOnboarded records when registration finished; the first time is kept.
func (r *Repository) MarkOnboarded(ctx context.Context, id uuid.UUID, at time.Time) error {
	err := database.Conn(ctx, r.db).Model(&User{}).
		Where("id = ? AND onboarding_completed_at IS NULL", id).
		Update("onboarding_completed_at", at).Error
	return database.MapError("user.MarkOnboarded", err)
}
