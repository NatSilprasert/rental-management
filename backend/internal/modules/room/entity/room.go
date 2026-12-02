// Package entity is the room domain model. A room carries everything about
// itself, including the condo property it's in: there's no separate property
// record to keep in sync.
//
// Money is stored in satang (1/100 baht) so sums never lose precision.
package entity

import (
	"slices"
	"time"

	"github.com/google/uuid"
)

type RoomType string //	@name	RoomType

var RoomTypes = []RoomType{"studio", "one_bedroom", "two_bedroom", "three_bedroom", "duplex", "penthouse"}

func (t RoomType) Valid() bool { return slices.Contains(RoomTypes, t) }

type RoomStatus string //	@name	RoomStatus

const (
	StatusAvailable   RoomStatus = "available"
	StatusReserved    RoomStatus = "reserved"
	StatusOccupied    RoomStatus = "occupied"
	StatusMaintenance RoomStatus = "maintenance"
	StatusUnlisted    RoomStatus = "unlisted" // not open for rent
)

var RoomStatuses = []RoomStatus{StatusAvailable, StatusReserved, StatusOccupied, StatusMaintenance, StatusUnlisted}

func (s RoomStatus) Valid() bool { return slices.Contains(RoomStatuses, s) }

// TakesDate reports whether a room in this status can say when it's free.
func (s RoomStatus) TakesDate() bool { return s == StatusAvailable || s == StatusReserved }

// Facility is something the whole property shares, such as a pool.
type Facility string //	@name	Facility

var Facilities = []Facility{
	"security_24h", "cctv", "keycard", "parking", "ev_charger",
	"pool", "kids_pool", "jacuzzi", "sauna", "steam_room",
	"fitness", "garden", "playground", "jogging_track", "rooftop",
	"coworking", "library", "meeting_room", "laundry", "convenience_store",
	"restaurant", "shuttle", "bbq", "pet_area",
}

// Amenity is something inside the room, such as a microwave.
type Amenity string //	@name	Amenity

var Amenities = []Amenity{
	"fully_furnished", "air_conditioner", "water_heater", "refrigerator", "microwave",
	"stove", "washing_machine", "tv", "internet", "bed", "wardrobe", "sofa",
	"desk", "dining_table", "bathtub", "digital_lock",
}

type Room struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	Details
	CreatedAt time.Time
	UpdatedAt time.Time

	// Photos are in display order; the first is the cover.
	Photos []Photo
}

// Details are the fields people edit. Optional numbers are nil when unknown.
type Details struct {
	PropertyName string
	Address      string
	// Latitude and Longitude are both set or both nil.
	Latitude  *float64
	Longitude *float64
	Building  string
	Floor     string
	Number    string

	Type      RoomType
	SizeSqm   *float64
	Bedrooms  *int
	Bathrooms *int

	Status        RoomStatus
	AvailableFrom *time.Time // a date

	Rent    *int64 // satang per month
	Deposit *int64 // satang

	Facilities  []Facility
	Amenities   []Amenity
	Description string // about the room and its property
}
