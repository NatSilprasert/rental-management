// Package postgres is the chatbot module's database adapter.
package postgres

import (
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	workspacepg "rental-management/backend/internal/modules/workspace/adapter/postgres"
)

// Intent is the "chat_intents" table.
type Intent struct {
	ID          uuid.UUID             `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt   time.Time             `gorm:"not null"`
	UpdatedAt   time.Time             `gorm:"not null"`
	WorkspaceID uuid.UUID             `gorm:"type:uuid;not null;uniqueIndex:idx_chat_intents_key,priority:1;uniqueIndex:idx_chat_intents_name,priority:1"`
	Workspace   workspacepg.Workspace `gorm:"constraint:OnDelete:CASCADE"`
	Key         string                `gorm:"not null;uniqueIndex:idx_chat_intents_key,priority:2"`

	Name      string   `gorm:"not null;uniqueIndex:idx_chat_intents_name,priority:2"`
	Examples  []string `gorm:"type:jsonb;not null;default:'[]';serializer:json"`
	ReplyText string   `gorm:"type:text;not null"`
	Active    bool     `gorm:"not null"`
}

func (Intent) TableName() string { return "chat_intents" }

// Settings is the "chatbot_settings" table, one row per workspace.
type Settings struct {
	WorkspaceID uuid.UUID             `gorm:"type:uuid;primaryKey"`
	Workspace   workspacepg.Workspace `gorm:"constraint:OnDelete:CASCADE"`
	CreatedAt   time.Time             `gorm:"not null"`
	UpdatedAt   time.Time             `gorm:"not null"`
	Personality string                `gorm:"type:text;not null;default:'friendly_female'"`
	// The fixed replies are empty until the owner writes their own: then the
	// character's own are used.
	GreetingText *string `gorm:"type:text"`
	OffTopicText *string `gorm:"type:text"`
	HandoffText  *string `gorm:"type:text"`
	GoodbyeText  *string `gorm:"type:text"`
	Knowledge    string  `gorm:"type:text;not null;default:''"`
}

func (Settings) TableName() string { return "chatbot_settings" }

func (i Intent) toEntity() entity.Intent {
	return entity.Intent{
		ID: i.ID, WorkspaceID: i.WorkspaceID, Key: i.Key, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt,
		IntentDetails: entity.IntentDetails{
			Name: i.Name, Examples: i.Examples, ReplyText: i.ReplyText, Active: i.Active,
		},
	}
}

func columns(d entity.IntentDetails) Intent {
	return Intent{
		Name: d.Name, Examples: d.Examples, ReplyText: d.ReplyText, Active: d.Active,
	}
}
