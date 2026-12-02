package roomsearch

import (
	"math"
	"regexp"
	"strconv"

	"rental-management/backend/internal/modules/chatbot/port"
)

var leadingN = regexp.MustCompile(`^\s*([0-9]+)`)

// bedroomsOf is how many bedrooms a room has, from its count or its type; -1
// when neither says.
func bedroomsOf(r port.RoomInfo) int {
	if r.Bedrooms != nil {
		return *r.Bedrooms
	}
	switch r.Type {
	case "studio":
		return 0
	case "one_bedroom":
		return 1
	case "two_bedroom":
		return 2
	case "three_bedroom":
		return 3
	}
	return -1
}

// sizeFits is whether a room is about the size asked for: within 2 sq m or 8%.
func sizeFits(r port.RoomInfo, size float64) bool {
	return r.SizeSqm != nil && math.Abs(*r.SizeSqm-size) <= max(2, size*0.08)
}

// floorOf is the number a room's floor starts with ("12", "12A"), or -1.
func floorOf(r port.RoomInfo) int {
	m := leadingN.FindStringSubmatch(r.Floor)
	if m == nil {
		return -1
	}
	n, _ := strconv.Atoi(m[1])
	return n
}
