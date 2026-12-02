package roomsearch

import (
	"regexp"
	"strings"

	"rental-management/backend/internal/modules/chatbot/port"
)

var (
	// "พระรามที่ 3" and "พระราม 3" are the same place.
	thatNumber = regexp.MustCompile(`ที่\s*(\d)`)
	bracketed  = regexp.MustCompile(`\(.*?\)`)
	spaces     = regexp.MustCompile(`\s+`)
	// What an address calls a street, district or province; the name after it
	// is what people say.
	placeWords = []string{"ถนน", "ซอย", "แขวง", "เขต", "ตำบล", "อำเภอ", "จังหวัด"}
)

// minPlace is the shortest piece of a place name that can stand for it: คอนโดที่สาทร
// finds สาทรใต้, but สวน alone doesn't find สวนหลวง.
const minPlace = 4

// ProjectAt finds the project a message points to by where it is: the street,
// district or name it shares with the project's name or address, as in
// "คอนโดที่สาทร". It answers only when one project fits; a place shared by
// several, such as กรุงเทพมหานคร, says nothing.
func ProjectAt(message string, rooms []port.RoomInfo) string {
	text := plain(message)
	var found string
	for _, name := range projectNames(rooms) {
		var address string
		for _, r := range rooms {
			if r.ProjectName == name {
				address = r.Address
				break
			}
		}
		if !mentions(text, name+" "+address) {
			continue
		}
		if found != "" {
			return ""
		}
		found = name
	}
	return found
}

func projectNames(rooms []port.RoomInfo) []string {
	var out []string
	seen := map[string]bool{}
	for _, r := range rooms {
		if !seen[r.ProjectName] {
			seen[r.ProjectName] = true
			out = append(out, r.ProjectName)
		}
	}
	return out
}

// mentions is whether the text names any place in a project's name or address.
func mentions(text, where string) bool {
	where = bracketed.ReplaceAllString(where, " ")
	for _, piece := range spaces.Split(thatNumber.ReplaceAllString(where, "$1"), -1) {
		for _, w := range placeWords {
			piece = strings.TrimPrefix(piece, w)
		}
		piece = plain(piece)
		runes := []rune(piece)
		if len(runes) < minPlace {
			if len(runes) >= 3 && strings.Contains(text, piece) {
				return true
			}
			continue
		}
		for n := minPlace; n <= len(runes); n++ {
			if strings.Contains(text, string(runes[:n])) {
				return true
			}
		}
	}
	return false
}

func plain(s string) string {
	s = thatNumber.ReplaceAllString(strings.ToLower(s), "$1")
	return strings.ReplaceAll(s, " ", "")
}
