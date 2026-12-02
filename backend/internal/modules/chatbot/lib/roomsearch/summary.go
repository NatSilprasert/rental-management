package roomsearch

import (
	"slices"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
)

// Properties sums up each property's rooms for rent, for the AI to know what
// there is without every room's details: where it is, its kinds of room, how
// many are free, its rents and its room numbers.
func Properties(rooms []port.RoomInfo) []port.Property {
	var out []port.Property
	for _, name := range propertiesOf(rooms) {
		p := port.Property{Name: name}
		for _, r := range rooms {
			if r.PropertyName != name || !r.ForRent() {
				continue
			}
			if p.Address == "" {
				p.Address = r.Address
			}
			p.Total++
			if r.Available() {
				p.Free++
			}
			if !slices.Contains(p.Kinds, r.Type) {
				p.Kinds = append(p.Kinds, r.Type)
			}
			if r.Rent != nil {
				if p.RentLow == nil || *r.Rent < *p.RentLow {
					p.RentLow = r.Rent
				}
				if p.RentHigh == nil || *r.Rent > *p.RentHigh {
					p.RentHigh = r.Rent
				}
			}
			if r.Deposit != nil {
				if p.DepositLow == nil || *r.Deposit < *p.DepositLow {
					p.DepositLow = r.Deposit
				}
				if p.DepositHigh == nil || *r.Deposit > *p.DepositHigh {
					p.DepositHigh = r.Deposit
				}
			}
			p.Rooms = append(p.Rooms, r.Number)
			for _, f := range r.Facilities {
				if !slices.Contains(p.Facilities, f) {
					p.Facilities = append(p.Facilities, f)
				}
			}
		}
		if p.Total == 0 {
			continue
		}
		slices.SortFunc(p.Kinds, func(a, b string) int { return slices.Index(entity.RoomTypes, a) - slices.Index(entity.RoomTypes, b) })
		out = append(out, p)
	}
	return out
}
