package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
	workspacepg "rental-management/backend/internal/modules/workspace/adapter/postgres"
	"rental-management/backend/internal/platform/database"
)

type Repository struct{ db *gorm.DB }

var _ port.Repository = (*Repository)(nil)

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) scoped(ctx context.Context, workspaceID uuid.UUID) *gorm.DB {
	return database.Conn(ctx, r.db).Scopes(database.InWorkspace(workspaceID))
}

func (r *Repository) ListIntents(ctx context.Context, workspaceID uuid.UUID) ([]entity.Intent, error) {
	var ms []Intent
	// IDs break ties between topics added in the same moment.
	if err := r.scoped(ctx, workspaceID).Order("created_at, id").Find(&ms).Error; err != nil {
		return nil, database.MapError("chatbot.ListIntents", err)
	}
	out := make([]entity.Intent, len(ms))
	for i, m := range ms {
		out[i] = m.toEntity()
	}
	return out, nil
}

func (r *Repository) getIntent(ctx context.Context, workspaceID, id uuid.UUID) (*entity.Intent, error) {
	var m Intent
	if err := r.scoped(ctx, workspaceID).Take(&m, "id = ?", id).Error; err != nil {
		return nil, database.MapError("chatbot.getIntent", err)
	}
	out := m.toEntity()
	return &out, nil
}

func (r *Repository) CreateIntent(ctx context.Context, i *entity.Intent) (*entity.Intent, error) {
	m := columns(i.IntentDetails)
	m.ID, m.WorkspaceID, m.Key = i.ID, i.WorkspaceID, i.Key
	if err := database.Conn(ctx, r.db).Omit("Workspace").Create(&m).Error; err != nil {
		return nil, database.MapError("chatbot.CreateIntent", err)
	}
	return r.getIntent(ctx, i.WorkspaceID, m.ID)
}

// UpdateIntent writes every editable column, zero values included.
func (r *Repository) UpdateIntent(ctx context.Context, workspaceID, id uuid.UUID, d entity.IntentDetails) (*entity.Intent, error) {
	m := columns(d)
	res := r.scoped(ctx, workspaceID).Model(&Intent{}).Where("id = ?", id).
		Select("Name", "Examples", "ReplyText", "Active", "UpdatedAt").Updates(&m)
	if err := requireRow("chatbot.UpdateIntent", res); err != nil {
		return nil, err
	}
	return r.getIntent(ctx, workspaceID, id)
}

func (r *Repository) DeleteIntent(ctx context.Context, workspaceID, id uuid.UUID) error {
	return requireRow("chatbot.DeleteIntent", r.scoped(ctx, workspaceID).Delete(&Intent{}, "id = ?", id))
}

func (r *Repository) LockWorkspace(ctx context.Context, workspaceID uuid.UUID) error {
	var w workspacepg.Workspace
	// NO KEY UPDATE leaves other tables free to refer to the workspace meanwhile.
	err := database.Conn(ctx, r.db).Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Select("id").Take(&w, "id = ?", workspaceID).Error
	return database.MapError("chatbot.LockWorkspace", err)
}

func (r *Repository) GetSettings(ctx context.Context, workspaceID uuid.UUID) (*entity.Settings, error) {
	var m Settings
	if err := r.scoped(ctx, workspaceID).Take(&m).Error; err != nil {
		return nil, database.MapError("chatbot.GetSettings", err)
	}
	return toSettings(m), nil
}

// toSettings fills in the character's own reply wherever the owner hasn't
// written one.
func toSettings(m Settings) *entity.Settings {
	s := entity.WithPersona(entity.Settings{WorkspaceID: m.WorkspaceID, Knowledge: m.Knowledge}, entity.Personality(m.Personality))
	for text, own := range map[*string]*string{&s.GreetingText: m.GreetingText, &s.OffTopicText: m.OffTopicText, &s.HandoffText: m.HandoffText, &s.GoodbyeText: m.GoodbyeText} {
		if own != nil {
			*text = *own
		}
	}
	return &s
}

func (r *Repository) SaveSettings(ctx context.Context, s entity.Settings) (*entity.Settings, error) {
	// A reply that is the character's own is kept as "not written", so that
	// changing the character changes it too.
	own := entity.WithPersona(entity.Settings{}, s.Personality)
	written := func(text, theirs string) *string {
		if text == theirs {
			return nil
		}
		return &text
	}
	m := Settings{
		WorkspaceID: s.WorkspaceID, Personality: string(s.Personality), Knowledge: s.Knowledge,
		GreetingText: written(s.GreetingText, own.GreetingText), OffTopicText: written(s.OffTopicText, own.OffTopicText),
		HandoffText: written(s.HandoffText, own.HandoffText), GoodbyeText: written(s.GoodbyeText, own.GoodbyeText),
	}
	err := database.Conn(ctx, r.db).Omit("Workspace").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "workspace_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"personality", "greeting_text", "off_topic_text", "handoff_text", "goodbye_text", "knowledge", "updated_at"}),
	}).Create(&m).Error
	if err != nil {
		return nil, database.MapError("chatbot.SaveSettings", err)
	}
	return r.GetSettings(ctx, s.WorkspaceID)
}

// requireRow turns "0 rows affected" into NotFound for update/delete-by-id.
func requireRow(op string, res *gorm.DB) error {
	if res.Error != nil {
		return database.MapError(op, res.Error)
	}
	if res.RowsAffected == 0 {
		return database.MapError(op, gorm.ErrRecordNotFound)
	}
	return nil
}
