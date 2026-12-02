// Package rooms implements the chatbot's port.Rooms with the room module.
package rooms

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/port"
	roomentity "rental-management/backend/internal/modules/room/entity"
	roomport "rental-management/backend/internal/modules/room/port"
)

// roomLister is the part of the room module this adapter uses.
type roomLister interface {
	ListRooms(ctx context.Context, workspaceID uuid.UUID, f roomport.Filter) ([]roomentity.Room, error)
}

type Adapter struct{ rooms roomLister }

var _ port.Rooms = (*Adapter)(nil)

func New(rooms roomLister) *Adapter { return &Adapter{rooms: rooms} }

func (a *Adapter) AllRooms(ctx context.Context, workspaceID uuid.UUID) ([]port.RoomInfo, error) {
	rooms, err := a.rooms.ListRooms(ctx, workspaceID, roomport.Filter{})
	if err != nil {
		return nil, err
	}
	out := make([]port.RoomInfo, 0, len(rooms))
	for _, r := range rooms {
		info := port.RoomInfo{
			ID: r.ID, PropertyName: r.PropertyName, Address: r.Address, Latitude: r.Latitude, Longitude: r.Longitude,
			Building: r.Building, Floor: r.Floor, Number: r.Number, Type: string(r.Type),
			SizeSqm: r.SizeSqm, Bedrooms: r.Bedrooms, Bathrooms: r.Bathrooms,
			Status: string(r.Status), AvailableFrom: r.AvailableFrom, Rent: r.Rent, Deposit: r.Deposit, Description: r.Description,
			PhotoURL: cover(r.Photos), Photos: shown(r.Photos),
		}
		for _, f := range r.Facilities {
			info.Facilities = append(info.Facilities, string(f))
		}
		for _, f := range r.Amenities {
			info.Amenities = append(info.Amenities, string(f))
		}
		out = append(out, info)
	}
	return out, nil
}

// cover is the first photo LINE can show in a card: it takes JPEG and PNG only.
func cover(photos []roomentity.Photo) string {
	for _, p := range photos {
		if p.ContentType == "image/jpeg" || p.ContentType == "image/png" {
			return p.URL
		}
	}
	return ""
}

// shown are the photos LINE can show, in order.
func shown(photos []roomentity.Photo) []string {
	var out []string
	for _, p := range photos {
		if p.ContentType == "image/jpeg" || p.ContentType == "image/png" {
			out = append(out, p.URL)
		}
	}
	return out
}
