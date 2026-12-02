package entity

import (
	"slices"
	"strings"

	"rental-management/backend/internal/platform/apperr"
)

// Normalize trims text and checks the rules a room must follow. Picked
// facilities and amenities keep the order of their list, without repeats.
func (d *Details) Normalize() error {
	for _, f := range []*string{&d.PropertyName, &d.Address, &d.Building, &d.Floor, &d.Number, &d.Description} {
		*f = strings.TrimSpace(*f)
	}
	switch {
	case d.PropertyName == "":
		return apperr.Validation("Property name is required")
	case d.Number == "":
		return apperr.Validation("Room number is required")
	case !d.Type.Valid():
		return apperr.Validation("Invalid room type")
	case !d.Status.Valid():
		return apperr.Validation("Invalid room status")
	}
	var ok bool
	if d.Facilities, ok = pick(Facilities, d.Facilities); !ok {
		return apperr.Validation("Invalid facility")
	}
	if d.Amenities, ok = pick(Amenities, d.Amenities); !ok {
		return apperr.Validation("Invalid amenity")
	}
	if (d.Latitude == nil) != (d.Longitude == nil) {
		return apperr.Validation("Pick a location on the map or clear it")
	}
	if d.Latitude != nil && (*d.Latitude < -90 || *d.Latitude > 90 || *d.Longitude < -180 || *d.Longitude > 180) {
		return apperr.Validation("Location is out of range")
	}
	if !d.Status.TakesDate() {
		d.AvailableFrom = nil
	}
	return nil
}

// pick returns the items of all that were chosen, in list order; ok is false
// if something chosen isn't in the list.
func pick[T comparable](all, chosen []T) ([]T, bool) {
	for _, c := range chosen {
		if !slices.Contains(all, c) {
			return nil, false
		}
	}
	out := make([]T, 0, len(chosen))
	for _, a := range all {
		if slices.Contains(chosen, a) {
			out = append(out, a)
		}
	}
	return out, true
}
