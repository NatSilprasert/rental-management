package database

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Base is embedded by every GORM model: UUID primary key + timestamps.
type Base struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// SoftDelete is embedded by models that are soft-deleted (properties, rooms…).
type SoftDelete struct {
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// InWorkspace scopes a query to one workspace. Every workspace-owned query
// must use it: db.Scopes(database.InWorkspace(wid)).
func InWorkspace(workspaceID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("workspace_id = ?", workspaceID)
	}
}

// Paginate applies limit/offset with sane bounds.
func Paginate(page, pageSize int) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page < 1 {
			page = 1
		}
		switch {
		case pageSize <= 0:
			pageSize = 20
		case pageSize > 100:
			pageSize = 100
		}
		return db.Offset((page - 1) * pageSize).Limit(pageSize)
	}
}
