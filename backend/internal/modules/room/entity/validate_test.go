package entity

import (
	"testing"
	"time"

	"rental-management/backend/internal/platform/apperr"
)

func valid() Details {
	return Details{PropertyName: " Ideo ", Number: " 1203 ", Type: "studio", Status: StatusAvailable}
}

func TestNormalize(t *testing.T) {
	d := valid()
	d.Facilities = []Facility{"pool", "security_24h", "pool"}
	d.Amenities = []Amenity{"microwave", "fully_furnished"}
	if err := d.Normalize(); err != nil {
		t.Fatal(err)
	}
	if d.PropertyName != "Ideo" || d.Number != "1203" {
		t.Errorf("not trimmed: %q %q", d.PropertyName, d.Number)
	}
	if len(d.Facilities) != 2 || d.Facilities[0] != "security_24h" || d.Amenities[0] != "fully_furnished" {
		t.Errorf("picks not in list order without repeats: %v %v", d.Facilities, d.Amenities)
	}

	date := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	d = valid()
	d.Status, d.AvailableFrom = StatusOccupied, &date
	if err := d.Normalize(); err != nil || d.AvailableFrom != nil {
		t.Errorf("occupied room should drop availableFrom, got %v (err %v)", d.AvailableFrom, err)
	}
}

func TestNormalizeRejects(t *testing.T) {
	broken := map[string]func(*Details){
		"no property":   func(d *Details) { d.PropertyName = " " },
		"no number":     func(d *Details) { d.Number = "" },
		"bad type":      func(d *Details) { d.Type = "castle" },
		"bad status":    func(d *Details) { d.Status = "" },
		"bad facility":  func(d *Details) { d.Facilities = []Facility{"helipad"} },
		"bad amenity":   func(d *Details) { d.Amenities = []Amenity{"butler"} },
		"half location": func(d *Details) { lat := 13.7; d.Latitude = &lat },
		"off the map": func(d *Details) {
			lat, lng := 91.0, 100.0
			d.Latitude, d.Longitude = &lat, &lng
		},
	}
	for name, breakIt := range broken {
		d := valid()
		breakIt(&d)
		if err := d.Normalize(); apperr.KindOf(err) != apperr.KindValidation {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}
