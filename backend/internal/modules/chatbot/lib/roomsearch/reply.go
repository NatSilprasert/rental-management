package roomsearch

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
)

// nothingFree says there's no free room, in the project if there's one, and
// when the first frees up.
func nothingFree(v Voice, project string, rooms []port.RoomInfo, today time.Time) string {
	text := v.say(phNoFree)
	if project != "" {
		text = v.say(phNoFreeIn, project)
	}
	if soon := freesUp(v, rooms, today); soon != "" {
		text += " " + soon
	}
	return text
}

// freesUp names the room that frees up first, if any says when.
func freesUp(v Voice, rooms []port.RoomInfo, today time.Time) string {
	var first *port.RoomInfo
	for i, r := range rooms {
		if r.AvailableFrom != nil && !r.AvailableFrom.Before(today) && (first == nil || r.AvailableFrom.Before(*first.AvailableFrom)) {
			first = &rooms[i]
		}
	}
	if first == nil {
		return ""
	}
	return v.say(phFreesUp, first.Number, v.date(*first.AvailableFrom))
}

// whichProject asks which project, with a button for each that asks again
// about that project (ask is the question, %s the project).
func whichProject(v Voice, rooms []port.RoomInfo, projects []string, ask string) port.Reply {
	// Projects with free rooms come first.
	slices.SortStableFunc(projects, func(a, b string) int {
		return cmp.Compare(freeIn(rooms, b), freeIn(rooms, a))
	})
	reply := port.Reply{Text: v.say(phWhichProject)}
	for _, p := range projects[:min(len(projects), maxQuickReplies)] {
		reply.QuickReplies = append(reply.QuickReplies, port.QuickReply{Label: label(p), Text: fmt.Sprintf(ask, p)})
	}
	return reply
}

func freeIn(rooms []port.RoomInfo, project string) int {
	n := 0
	for _, r := range rooms {
		if r.ProjectName == project && r.Available() {
			n++
		}
	}
	return n
}

// kindButtons are a button for each kind of free room, when there's more than one kind.
func kindButtons(v Voice, project string, free []port.RoomInfo) []port.QuickReply {
	var kinds []string
	for _, r := range free {
		if !slices.Contains(kinds, r.Type) {
			kinds = append(kinds, r.Type)
		}
	}
	if len(kinds) < 2 {
		return nil
	}
	slices.SortFunc(kinds, func(a, b string) int {
		return cmp.Compare(slices.Index(entity.RoomTypes, a), slices.Index(entity.RoomTypes, b))
	})
	var out []port.QuickReply
	for _, k := range kinds[:min(len(kinds), maxQuickReplies)] {
		name := v.kind(k)
		text := strings.TrimSpace(project + " " + name + " ยังว่างไหม")
		if v.English {
			text = strings.TrimSpace("Any " + name + " free at " + project + "?")
		}
		out = append(out, port.QuickReply{Label: label(name), Text: text})
	}
	return out
}

func label(s string) string {
	if r := []rune(s); len(r) > quickLabelRunes {
		return string(r[:quickLabelRunes-1]) + "…"
	}
	return s
}

// describe names what was asked for: "Ideo Mobi 1 ห้องนอน".
func describe(v Voice, project string, f port.Filters) string {
	parts := []string{}
	if project != "" {
		parts = append(parts, project)
	}
	switch {
	case f.RoomType != "":
		parts = append(parts, v.kind(f.RoomType))
	case f.Bedrooms != nil:
		parts = append(parts, v.pick(fmt.Sprintf("%d ห้องนอน", *f.Bedrooms), fmt.Sprintf("%d bedroom", *f.Bedrooms)))
	}
	if f.SizeSqm != nil {
		parts = append(parts, fmt.Sprintf("%g %s", *f.SizeSqm, v.pick("ตร.ม.", "sq m")))
	}
	switch {
	case f.RentAbout != nil:
		parts = append(parts, v.pick("ราคาประมาณ ", "about ")+v.baht(*f.RentAbout))
	case f.RentMin != nil && f.RentMax != nil:
		parts = append(parts, v.pick("ราคา ", "")+formatBaht(*f.RentMin)+"-"+v.baht(*f.RentMax))
	case f.RentMax != nil:
		parts = append(parts, v.pick("ไม่เกิน ", "up to ")+v.baht(*f.RentMax))
	case f.RentMin != nil:
		parts = append(parts, v.pick("ตั้งแต่ ", "from ")+v.baht(*f.RentMin))
	}
	if len(parts) == 0 {
		return v.pick("ห้องที่ถามถึง", "The rooms you asked about")
	}
	return strings.Join(parts, " ")
}

// statusLine says how a room is: "ห้อง A202 (Ideo Mobi · 1 ห้องนอน · 12,000 บาท) ยังว่างอยู่ค่ะ".
func statusLine(v Voice, r port.RoomInfo, today time.Time) string {
	what := []string{r.ProjectName}
	if r.ForRent() {
		what = append(what, v.kind(r.Type))
		if r.Rent != nil {
			what = append(what, v.baht(*r.Rent))
		}
	}
	line := fmt.Sprintf("%s (%s) ", v.room(r.Number), strings.Join(what, " · "))
	future := r.AvailableFrom != nil && r.AvailableFrom.After(today)
	switch r.Status {
	case "available":
		if future {
			return line + v.say(phAvailableFrom, v.date(*r.AvailableFrom))
		}
		return line + v.say(phAvailable)
	case "reserved":
		return line + v.say(phReserved)
	case "occupied":
		if future {
			return line + v.say(phOccupiedUntil, v.date(*r.AvailableFrom))
		}
		return line + v.say(phOccupied)
	case "maintenance":
		return line + v.say(phMaintenance)
	case "unlisted":
		return line + v.say(phUnlisted)
	}
	return line + v.say(phStatusOther, entity.Thai(entity.StatusThai, r.Status))
}

// formatBaht writes satang as whole baht with separators: "12,000".
func formatBaht(satang int64) string {
	s := strconv.FormatInt(satang/100, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func splitFree(rooms []port.RoomInfo, moveIn *time.Time) (free, taken []port.RoomInfo) {
	for _, r := range rooms {
		if freeBy(r, moveIn) {
			free = append(free, r)
		} else {
			taken = append(taken, r)
		}
	}
	return sortByRent(free), sortByRent(taken)
}

// projectsOf lists the projects the rooms belong to, in the order they appear.
func projectsOf(rooms []port.RoomInfo) []string {
	var out []string
	for _, r := range rooms {
		if !slices.Contains(out, r.ProjectName) {
			out = append(out, r.ProjectName)
		}
	}
	return out
}

// roomsReply shows the cheapest rooms first, as many as a reply holds.
func roomsReply(text string, rooms []port.RoomInfo) port.Reply {
	rooms = sortByRent(slices.Clone(rooms))
	return port.Reply{Text: text, TotalRooms: len(rooms), Rooms: rooms[:min(len(rooms), port.MaxListed)]}
}

// sortByRent puts the cheapest first, and rooms without a rent last.
func sortByRent(rooms []port.RoomInfo) []port.RoomInfo {
	slices.SortStableFunc(rooms, func(a, b port.RoomInfo) int {
		switch {
		case a.Rent == nil && b.Rent == nil:
			return 0
		case a.Rent == nil:
			return 1
		case b.Rent == nil:
			return -1
		}
		return cmp.Compare(*a.Rent, *b.Rent)
	})
	return rooms
}
