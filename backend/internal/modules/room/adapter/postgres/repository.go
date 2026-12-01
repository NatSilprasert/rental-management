package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/modules/room/port"
	"rental-management/backend/internal/platform/database"
)

type Repository struct {
	db *gorm.DB
}

var _ port.Repository = (*Repository)(nil)

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) scoped(ctx context.Context, workspaceID uuid.UUID) *gorm.DB {
	return database.Conn(ctx, r.db).Scopes(database.InWorkspace(workspaceID))
}

// withPhotos loads each room's photos in display order.
func withPhotos(db *gorm.DB) *gorm.DB {
	return db.Preload("Photos", func(db *gorm.DB) *gorm.DB { return db.Order("position, created_at") })
}

func (r *Repository) Create(ctx context.Context, room *entity.Room) (*entity.Room, error) {
	m := columns(room.Details)
	m.WorkspaceID = room.WorkspaceID
	if err := database.Conn(ctx, r.db).Omit("Workspace", "Photos").Create(&m).Error; err != nil {
		return nil, database.MapError("room.Create", err)
	}
	return r.Get(ctx, room.WorkspaceID, m.ID)
}

func (r *Repository) List(ctx context.Context, workspaceID uuid.UUID, f port.Filter) ([]entity.Room, error) {
	q := r.scoped(ctx, workspaceID).Scopes(withPhotos)
	if f.ProjectName != "" {
		q = q.Where("project_name = ?", f.ProjectName)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	var ms []Room
	// Shorter numbers first, so 901 comes before 1001.
	if err := q.Order("project_name, building, length(number), number").Find(&ms).Error; err != nil {
		return nil, database.MapError("room.List", err)
	}
	out := make([]entity.Room, len(ms))
	for i, m := range ms {
		out[i] = m.toEntity()
	}
	return out, nil
}

func (r *Repository) Get(ctx context.Context, workspaceID, id uuid.UUID) (*entity.Room, error) {
	var m Room
	if err := r.scoped(ctx, workspaceID).Scopes(withPhotos).Take(&m, "id = ?", id).Error; err != nil {
		return nil, database.MapError("room.Get", err)
	}
	out := m.toEntity()
	return &out, nil
}

// Update writes every editable column, zero values included.
func (r *Repository) Update(ctx context.Context, workspaceID, id uuid.UUID, d entity.Details) (*entity.Room, error) {
	m := columns(d)
	res := r.scoped(ctx, workspaceID).Model(&Room{}).Where("id = ?", id).
		Select("*").Omit("ID", "CreatedAt", "DeletedAt", "WorkspaceID", "Workspace", "Photos").Updates(&m)
	if err := requireRow("room.Update", res); err != nil {
		return nil, err
	}
	return r.Get(ctx, workspaceID, id)
}

func (r *Repository) UpdateStatus(ctx context.Context, workspaceID, id uuid.UUID, status entity.RoomStatus, availableFrom *time.Time) (*entity.Room, error) {
	res := r.scoped(ctx, workspaceID).Model(&Room{}).Where("id = ?", id).
		Updates(map[string]any{"status": status, "available_from": availableFrom})
	if err := requireRow("room.UpdateStatus", res); err != nil {
		return nil, err
	}
	return r.Get(ctx, workspaceID, id)
}

func (r *Repository) Delete(ctx context.Context, workspaceID, id uuid.UUID) error {
	return requireRow("room.Delete", r.scoped(ctx, workspaceID).Delete(&Room{}, "id = ?", id))
}

// --- photos ---

func (r *Repository) LockRoom(ctx context.Context, workspaceID, id uuid.UUID) error {
	var m Room
	err := r.scoped(ctx, workspaceID).Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Take(&m, "id = ?", id).Error
	return database.MapError("room.LockRoom", err)
}

func (r *Repository) CountPhotos(ctx context.Context, roomID uuid.UUID) (int, error) {
	var n int64
	err := database.Conn(ctx, r.db).Model(&Photo{}).Where("room_id = ?", roomID).Count(&n).Error
	return int(n), database.MapError("room.CountPhotos", err)
}

func (r *Repository) AddPhoto(ctx context.Context, p *entity.Photo) error {
	db := database.Conn(ctx, r.db)
	var next int
	err := db.Model(&Photo{}).Where("room_id = ?", p.RoomID).Select("COALESCE(MAX(position) + 1, 0)").Scan(&next).Error
	if err != nil {
		return database.MapError("room.AddPhoto", err)
	}
	m := Photo{
		ID: p.ID, WorkspaceID: p.WorkspaceID, RoomID: p.RoomID, Key: p.Key,
		ContentType: p.ContentType, Size: p.Size, Position: next,
	}
	return database.MapError("room.AddPhoto", db.Omit("Workspace").Create(&m).Error)
}

func (r *Repository) SetPhotoPositions(ctx context.Context, roomID uuid.UUID, photoIDs []uuid.UUID) error {
	db := database.Conn(ctx, r.db)
	for i, id := range photoIDs {
		err := db.Model(&Photo{}).Where("room_id = ? AND id = ?", roomID, id).Update("position", i).Error
		if err != nil {
			return database.MapError("room.SetPhotoPositions", err)
		}
	}
	return nil
}

func (r *Repository) DeletePhoto(ctx context.Context, workspaceID, roomID, photoID uuid.UUID) (*entity.Photo, error) {
	var m Photo
	err := r.scoped(ctx, workspaceID).Clauses(clause.Returning{}).
		Where("room_id = ? AND id = ?", roomID, photoID).Delete(&m).Error
	if err != nil {
		return nil, database.MapError("room.DeletePhoto", err)
	}
	if m.ID == uuid.Nil {
		return nil, database.MapError("room.DeletePhoto", gorm.ErrRecordNotFound)
	}
	out := m.toEntity()
	return &out, nil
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
