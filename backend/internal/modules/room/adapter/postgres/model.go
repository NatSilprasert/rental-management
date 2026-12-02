// Package postgres is the room module's database adapter. The GORM model and
// its mapping to the domain entity stay inside this package.
package postgres

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"rental-management/backend/internal/modules/room/entity"
	workspacepg "rental-management/backend/internal/modules/workspace/adapter/postgres"
)

// Room is the "rooms" table. A room number is unique per property and
// building among rooms that haven't been deleted.
type Room struct {
	ID          uuid.UUID             `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt   time.Time             `gorm:"not null"`
	UpdatedAt   time.Time             `gorm:"not null"`
	DeletedAt   gorm.DeletedAt        `gorm:"index"`
	WorkspaceID uuid.UUID             `gorm:"type:uuid;not null;uniqueIndex:idx_rooms_number,priority:1,where:deleted_at IS NULL;index:idx_rooms_workspace_status,priority:1"`
	Workspace   workspacepg.Workspace `gorm:"constraint:OnDelete:CASCADE"`

	PropertyName string   `gorm:"not null;uniqueIndex:idx_rooms_number,priority:2"`
	Address      string   `gorm:"type:text;not null;default:''"`
	Latitude     *float64 `gorm:"type:double precision"`
	Longitude    *float64 `gorm:"type:double precision"`
	Building     string   `gorm:"not null;default:'';uniqueIndex:idx_rooms_number,priority:3"`
	Floor        string   `gorm:"not null;default:''"`
	Number       string   `gorm:"not null;uniqueIndex:idx_rooms_number,priority:4"`

	Type      entity.RoomType `gorm:"type:text;not null"`
	SizeSqm   *float64        `gorm:"type:numeric(8,2)"`
	Bedrooms  *int            `gorm:"type:smallint"`
	Bathrooms *int            `gorm:"type:smallint"`

	Status        entity.RoomStatus `gorm:"type:text;not null;index:idx_rooms_workspace_status,priority:2"`
	AvailableFrom *time.Time        `gorm:"type:date"`

	Rent    *int64
	Deposit *int64

	Facilities  []entity.Facility `gorm:"type:jsonb;not null;default:'[]';serializer:json"`
	Amenities   []entity.Amenity  `gorm:"type:jsonb;not null;default:'[]';serializer:json"`
	Description string            `gorm:"type:text;not null;default:''"`

	Photos []Photo `gorm:"constraint:OnDelete:CASCADE"`
}

// Photo is the "room_photos" table.
type Photo struct {
	ID          uuid.UUID             `gorm:"type:uuid;primaryKey"`
	CreatedAt   time.Time             `gorm:"not null"`
	WorkspaceID uuid.UUID             `gorm:"type:uuid;not null"`
	Workspace   workspacepg.Workspace `gorm:"constraint:OnDelete:CASCADE"`
	RoomID      uuid.UUID             `gorm:"type:uuid;not null;index:idx_room_photos_order,priority:1"`
	Key         string                `gorm:"not null;uniqueIndex"`
	ContentType string                `gorm:"not null"`
	Size        int64                 `gorm:"not null"`
	Position    int                   `gorm:"not null;index:idx_room_photos_order,priority:2"`
}

func (Photo) TableName() string { return "room_photos" }

func (p Photo) toEntity() entity.Photo {
	return entity.Photo{
		ID: p.ID, WorkspaceID: p.WorkspaceID, RoomID: p.RoomID, Key: p.Key,
		ContentType: p.ContentType, Size: p.Size, Position: p.Position, CreatedAt: p.CreatedAt,
	}
}

func (r Room) toEntity() entity.Room {
	photos := make([]entity.Photo, len(r.Photos))
	for i, p := range r.Photos {
		photos[i] = p.toEntity()
	}
	return entity.Room{
		ID: r.ID, WorkspaceID: r.WorkspaceID, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, Photos: photos,
		Details: entity.Details{
			PropertyName: r.PropertyName, Address: r.Address, Latitude: r.Latitude, Longitude: r.Longitude, Building: r.Building, Floor: r.Floor, Number: r.Number,
			Type: r.Type, SizeSqm: r.SizeSqm, Bedrooms: r.Bedrooms, Bathrooms: r.Bathrooms,
			Status: r.Status, AvailableFrom: r.AvailableFrom, Rent: r.Rent, Deposit: r.Deposit,
			Facilities: r.Facilities, Amenities: r.Amenities, Description: r.Description,
		},
	}
}

func columns(d entity.Details) Room {
	return Room{
		PropertyName: d.PropertyName, Address: d.Address, Latitude: d.Latitude, Longitude: d.Longitude, Building: d.Building, Floor: d.Floor, Number: d.Number,
		Type: d.Type, SizeSqm: d.SizeSqm, Bedrooms: d.Bedrooms, Bathrooms: d.Bathrooms,
		Status: d.Status, AvailableFrom: d.AvailableFrom, Rent: d.Rent, Deposit: d.Deposit,
		Facilities: d.Facilities, Amenities: d.Amenities, Description: d.Description,
	}
}
