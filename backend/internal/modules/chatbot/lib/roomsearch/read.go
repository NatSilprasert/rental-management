package roomsearch

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"rental-management/backend/internal/modules/chatbot/lib/thaitext"
	"rental-management/backend/internal/modules/chatbot/port"
)

var leadingN = regexp.MustCompile(`^\s*([0-9]+)`)

// ReadFilters reads the room a message describes: its number, kind, size,
// floor, rent and when they'd move in, as people write them in Thai chat ("ไอดีโอ 1 นอน หมื่นสอง
// ชั้น 20 กว่าๆ"). The AI only says which project; the rest is read here. rooms
// are every room, to tell a room number from a price.
func ReadFilters(message string, rooms []port.RoomInfo, today time.Time) port.Filters {
	text := strings.ToLower(message)
	// A date is read first, so "1 ม.ค. 70" isn't taken for a room or a price.
	var f port.Filters
	if date, words := thaitext.ParseDate(text, today); date != nil {
		f.MoveIn = date
		text = strings.Replace(text, words, " ", 1)
	}
	f.RoomNumbers = ParseRoomNumbers(text, rooms)
	f.RoomType, f.Bedrooms = parseKind(text)
	f.SizeSqm = thaitext.ParseSize(text)
	f.FloorMin, f.FloorMax = thaitext.ParseFloor(text)
	f.RentMin, f.RentMax, f.RentAbout = thaitext.ParseRent(text, f.RoomNumbers)
	return f
}

// A room number after "ห้อง" or "room".
var namedRoom = regexp.MustCompile(`(?:ห้อง|room|rm\.?|เลขที่)\s*([a-z]?[0-9]{1,5}[a-z]?)`)

// ParseRoomNumbers reads the room numbers a message names: after "ห้อง", or on
// their own if a room has that number ("a202 ว่างไหม"). A short number after
// "ห้อง" must be a room that exists, as it's likely a count ("ห้อง 1 นอน").
func ParseRoomNumbers(text string, rooms []port.RoomInfo) []string {
	exists := func(n string) bool {
		return slices.ContainsFunc(rooms, func(r port.RoomInfo) bool { return strings.EqualFold(r.Number, n) })
	}
	var out []string
	add := func(n string) {
		if n = strings.ToUpper(n); !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	for _, m := range namedRoom.FindAllStringSubmatch(text, -1) {
		if exists(m[1]) || len(m[1]) >= 3 {
			add(m[1])
		}
	}
	// Latin letters and digits run together make a word; Thai around them doesn't.
	words := strings.FieldsFunc(text, func(r rune) bool { return r > unicode.MaxASCII || !(unicode.IsLetter(r) || unicode.IsDigit(r)) })
	for _, w := range words {
		hasLetter := strings.IndexFunc(w, unicode.IsLetter) >= 0
		hasDigit := strings.IndexFunc(w, unicode.IsDigit) >= 0
		if hasDigit && (hasLetter || len(w) >= 3) && exists(w) {
			add(w)
		}
	}
	return out
}

// --- kind of room ---

var (
	studioWord    = regexp.MustCompile(`สตูดิโอ|studio`)
	duplexWord    = regexp.MustCompile(`ดูเพล็กซ์|ดูเพล็ก|duplex`)
	penthouseWord = regexp.MustCompile(`เพนต์เฮาส์|เพนท์เฮาส์|เพ้นท์เฮาส์|penthouse`)
	bedroomWord   = regexp.MustCompile(`([1-5]|หนึ่ง|สอง|สาม|สี่|ห้า)\s*(?:ห้อง\s*)?(?:นอน|bedrooms?|beds?|br\b)`)
)

// parseKind reads the kind of room: a type with no bedroom count of its own,
// or a number of bedrooms.
func parseKind(text string) (roomType string, bedrooms *int) {
	switch {
	case penthouseWord.MatchString(text):
		roomType = "penthouse"
	case duplexWord.MatchString(text):
		roomType = "duplex"
	case studioWord.MatchString(text):
		roomType = "studio"
	}
	if m := bedroomWord.FindStringSubmatch(text); m != nil && roomType != "studio" {
		n := thaitext.Digit(m[1])
		bedrooms = &n
	}
	return roomType, bedrooms
}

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
