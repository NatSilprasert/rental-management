package database

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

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
