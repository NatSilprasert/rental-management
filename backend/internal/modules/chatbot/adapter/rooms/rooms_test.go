package rooms

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"

	roomentity "rental-management/backend/internal/modules/room/entity"
	roomport "rental-management/backend/internal/modules/room/port"
)

type lister struct {
	rooms []roomentity.Room
	asked roomport.Filter
}

func (l *lister) ListRooms(_ context.Context, _ uuid.UUID, f roomport.Filter) ([]roomentity.Room, error) {
	l.asked = f
	return l.rooms, nil
}

func TestAllRooms(t *testing.T) {
	l := &lister{rooms: []roomentity.Room{
		{Details: roomentity.Details{PropertyName: "A", Number: "1", Status: roomentity.StatusOccupied}},
		{Details: roomentity.Details{PropertyName: "A", Number: "2", Status: roomentity.StatusAvailable, Facilities: []roomentity.Facility{"pool"}, Amenities: []roomentity.Amenity{"tv"}},
			Photos: []roomentity.Photo{{URL: "cover.webp", ContentType: "image/webp"}, {URL: "second.jpg", ContentType: "image/jpeg"}}},
		{Details: roomentity.Details{PropertyName: "Hidden", Number: "3", Status: roomentity.StatusUnlisted}},
	}}
	got, err := New(l).AllRooms(context.Background(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	// Rooms not for rent come too: the bot names them only when asked about one.
	if len(got) != 3 || got[0].Status != "occupied" || got[1].Status != "available" || got[2].ForRent() {
		t.Fatalf("rooms: %+v", got)
	}
	if !slices.Equal(got[1].Facilities, []string{"pool"}) || !slices.Equal(got[1].Amenities, []string{"tv"}) {
		t.Errorf("lists: %+v", got[1])
	}
	// The cover is the first photo LINE can show, so a WebP is skipped.
	if got[1].PhotoURL != "second.jpg" || got[0].PhotoURL != "" {
		t.Errorf("photos: %q %q", got[0].PhotoURL, got[1].PhotoURL)
	}
	if l.asked != (roomport.Filter{}) {
		t.Errorf("the room module should be asked for everything: %+v", l.asked)
	}
}
