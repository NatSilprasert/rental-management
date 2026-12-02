package rest

import (
	"time"

	"rental-management/backend/internal/modules/room/entity"
)

// The request and response share RoomFields, so the two can't drift apart.
// `validate:"required"` only tells swag the key is always sent (gin validates
// with the `binding` tag); nullable values say so with x-nullable.
//
// Money is in satang (1/100 baht). Dates are "YYYY-MM-DD".
type RoomFields struct {
	PropertyName string   `json:"propertyName" binding:"required,max=150" validate:"required" example:"Ideo Mobi Sukhumvit"`
	Address      string   `json:"address" binding:"max=500" validate:"required"`
	Latitude     *float64 `json:"latitude" binding:"omitempty,min=-90,max=90" validate:"required" extensions:"x-nullable" example:"13.7051"`
	Longitude    *float64 `json:"longitude" binding:"omitempty,min=-180,max=180" validate:"required" extensions:"x-nullable" example:"100.6012"`
	Building     string   `json:"building" binding:"max=50" validate:"required" example:"A"`
	Floor        string   `json:"floor" binding:"max=20" validate:"required" example:"12"`
	Number       string   `json:"number" binding:"required,max=20" validate:"required" example:"1203"`

	Type      entity.RoomType `json:"type" binding:"required" validate:"required" enums:"studio,one_bedroom,two_bedroom,three_bedroom,duplex,penthouse"`
	SizeSqm   *float64        `json:"sizeSqm" binding:"omitempty,gt=0,lt=100000" validate:"required" extensions:"x-nullable"`
	Bedrooms  *int            `json:"bedrooms" binding:"omitempty,min=0,max=50" validate:"required" extensions:"x-nullable"`
	Bathrooms *int            `json:"bathrooms" binding:"omitempty,min=0,max=50" validate:"required" extensions:"x-nullable"`

	Status        entity.RoomStatus `json:"status" binding:"required" validate:"required" enums:"available,reserved,occupied,maintenance,unlisted"`
	AvailableFrom *string           `json:"availableFrom" binding:"omitempty,datetime=2006-01-02" validate:"required" format:"date" extensions:"x-nullable"`

	Rent    *int64 `json:"rent" binding:"omitempty,min=0" validate:"required" extensions:"x-nullable" example:"1500000"`
	Deposit *int64 `json:"deposit" binding:"omitempty,min=0" validate:"required" extensions:"x-nullable" example:"3000000"`

	Facilities  []entity.Facility `json:"facilities" binding:"max=50" validate:"required" enums:"security_24h,cctv,keycard,parking,ev_charger,pool,kids_pool,jacuzzi,sauna,steam_room,fitness,garden,playground,jogging_track,rooftop,coworking,library,meeting_room,laundry,convenience_store,restaurant,shuttle,bbq,pet_area"`
	Amenities   []entity.Amenity  `json:"amenities" binding:"max=50" validate:"required" enums:"fully_furnished,air_conditioner,water_heater,refrigerator,microwave,stove,washing_machine,tv,internet,bed,wardrobe,sofa,desk,dining_table,bathtub,digital_lock"`
	Description string            `json:"description" binding:"max=5000" validate:"required"`
} //	@name	RoomFields

type RoomRequest struct {
	RoomFields
} //	@name	RoomRequest

type RoomStatusRequest struct {
	Status        entity.RoomStatus `json:"status" binding:"required" enums:"available,reserved,occupied,maintenance,unlisted"`
	AvailableFrom *string           `json:"availableFrom" binding:"omitempty,datetime=2006-01-02" validate:"required" format:"date" extensions:"x-nullable"`
} //	@name	RoomStatusRequest

type PhotoResponse struct {
	ID  string `json:"id" binding:"required"`
	URL string `json:"url" binding:"required"`
} //	@name	Photo

type PhotoUploadRequest struct {
	ContentType string `json:"contentType" binding:"required,max=100" enums:"image/jpeg,image/png,image/webp"`
	Size        int64  `json:"size" binding:"required,min=1" example:"482133"`
} //	@name	PhotoUploadRequest

// PhotoUploadResponse says where to send the file: PUT it to url with headers
// within 10 minutes, then add the photo with uploadId.
type PhotoUploadResponse struct {
	UploadID string            `json:"uploadId" binding:"required"`
	URL      string            `json:"url" binding:"required"`
	Headers  map[string]string `json:"headers" binding:"required"`
} //	@name	PhotoUpload

type AddPhotoRequest struct {
	UploadID string `json:"uploadId" binding:"required,uuid"`
} //	@name	AddPhotoRequest

type RoomResponse struct {
	ID string `json:"id" binding:"required"`
	RoomFields
	// Photos are in display order; the first is the cover.
	Photos    []PhotoResponse `json:"photos" binding:"required"`
	CreatedAt time.Time       `json:"createdAt" binding:"required"`
	UpdatedAt time.Time       `json:"updatedAt" binding:"required"`
} //	@name	Room

type ReorderPhotosRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,max=50,dive,uuid"`
} //	@name	ReorderPhotosRequest

// --- mappers ---

// parseDate reads a "YYYY-MM-DD" that binding has already checked.
func parseDate(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	t, err := time.Parse(time.DateOnly, *s)
	if err != nil {
		return nil
	}
	return &t
}

func formatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.DateOnly)
	return &s
}

func (f RoomFields) details() entity.Details {
	return entity.Details{
		PropertyName: f.PropertyName, Address: f.Address, Latitude: f.Latitude, Longitude: f.Longitude, Building: f.Building, Floor: f.Floor, Number: f.Number,
		Type: f.Type, SizeSqm: f.SizeSqm, Bedrooms: f.Bedrooms, Bathrooms: f.Bathrooms,
		Status: f.Status, AvailableFrom: parseDate(f.AvailableFrom), Rent: f.Rent, Deposit: f.Deposit,
		Facilities: f.Facilities, Amenities: f.Amenities, Description: f.Description,
	}
}

func toRoomResponse(r *entity.Room) RoomResponse {
	d := r.Details
	photos := make([]PhotoResponse, len(r.Photos))
	for i, p := range r.Photos {
		photos[i] = PhotoResponse{ID: p.ID.String(), URL: p.URL}
	}
	return RoomResponse{
		ID: r.ID.String(),
		RoomFields: RoomFields{
			PropertyName: d.PropertyName, Address: d.Address, Latitude: d.Latitude, Longitude: d.Longitude, Building: d.Building, Floor: d.Floor, Number: d.Number,
			Type: d.Type, SizeSqm: d.SizeSqm, Bedrooms: d.Bedrooms, Bathrooms: d.Bathrooms,
			Status: d.Status, AvailableFrom: formatDate(d.AvailableFrom), Rent: d.Rent, Deposit: d.Deposit,
			Facilities: nonNil(d.Facilities), Amenities: nonNil(d.Amenities), Description: d.Description,
		},
		Photos:    photos,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

// nonNil makes an empty list encode as [] rather than null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
