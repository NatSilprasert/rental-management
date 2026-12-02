// Package roomsearch answers a tenant's or agent's question about rooms from
// the rooms themselves: it reads which room is meant from the message, finds the
// rooms that fit, and words how they are. Nothing here calls a service or an AI.
package roomsearch

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"

	"rental-management/backend/internal/modules/chatbot/port"
)

// Search finds the rooms a message is about and says how they are, in one of
// these ways:
//
//  1. one room fits: whether it's free, and a card
//  2. a room number several properties have: each room's state
//  3. two or three rooms fit: how many are free, and their cards
//  4. more fit: how many are free, the free ones' cards, and buttons by kind
//  5. none of those that fit is free: when the first one frees up, and other
//     free rooms in the property
//  6. none fits every condition: the nearest, after dropping conditions
//  7. a room number nobody has: a person is asked to check
//  8. no property or description, and several properties: which property?
//  9. nothing free at all
//
// Rooms not for rent appear only when asked about by number.

// Search texts. The bot answers in Thai.
const (
	maxFew          = 3  // up to this many rooms are all shown, free or not
	maxQuickReplies = 13 // LINE's limit
	quickLabelRunes = 20 // LINE's limit
)

// Search answers a question about rooms from every room the workspace has,
// and says which conditions it dropped to find the nearest.
func Search(rooms []port.RoomInfo, f port.Filters, today time.Time, v Voice) (port.Reply, []string, port.Reason) {
	reply, relaxed, reason := search(rooms, f, today, v)
	if f.MoveIn != nil && len(f.RoomNumbers) == 0 && len(reply.Rooms) > 0 {
		reply.Text = v.pick("สำหรับเข้าอยู่วันที่ ", "For moving in on ") + v.date(*f.MoveIn) + "\n" + reply.Text
	}
	return reply, relaxed, reason
}

// Close ends a reply about rooms with a push for the sale: a viewing when a
// room on show is free, other rooms when none is.
func Close(v Voice, reply port.Reply, moveIn *time.Time) port.Reply {
	switch {
	case slices.ContainsFunc(reply.Rooms, func(r port.RoomInfo) bool { return freeBy(r, moveIn) }):
		reply.Text += " " + v.say(phClose)
	case len(reply.Rooms) > 0:
		reply.Text += " " + v.say(phCloseTaken)
	}
	return reply
}

func search(rooms []port.RoomInfo, f port.Filters, today time.Time, v Voice) (port.Reply, []string, port.Reason) {
	if len(f.RoomNumbers) > 0 {
		reply, reason := byNumber(v, rooms, f, today)
		return reply, nil, reason
	}

	forRent := slices.DeleteFunc(slices.Clone(rooms), func(r port.RoomInfo) bool { return !r.ForRent() })
	properties := propertiesOf(forRent)
	property := f.Property
	if property == "" && len(properties) == 1 {
		property = properties[0]
	}
	if property == "" && !f.Any() && len(properties) > 1 {
		return whichProperty(v, forRent, properties, v.pick("%s ยังว่างไหม", "Any rooms free at %s?")), nil, port.ReasonNone // 8
	}
	scope := slices.DeleteFunc(forRent, func(r port.RoomInfo) bool { return property != "" && r.PropertyName != property })
	if len(scope) == 0 {
		return port.Reply{Text: nothingFree(v, property, nil, today)}, nil, port.ReasonNone // 9
	}

	fits := func(skip []string) []port.RoomInfo {
		return slices.DeleteFunc(slices.Clone(scope), func(r port.RoomInfo) bool { return !matches(r, f, skip) })
	}
	found := fits(nil)
	var relaxed []string
	for _, drop := range []string{"rent", "size", "floor", "bedrooms"} {
		if len(found) > 0 {
			break
		}
		if !has(f, drop) {
			continue
		}
		relaxed = append(relaxed, drop)
		found = fits(relaxed)
	}
	about := describe(v, property, f)
	switch {
	case len(found) == 0:
		return port.Reply{Text: nothingFree(v, property, scope, today)}, relaxed, port.ReasonNone // 9
	case len(relaxed) > 0:
		return nearest(v, found, f, relaxed, today), relaxed, port.ReasonNone // 6
	}
	found = preferExact(found, f)
	free := slices.DeleteFunc(slices.Clone(found), func(r port.RoomInfo) bool { return !freeBy(r, f.MoveIn) })
	switch {
	case len(found) == 1 && (len(free) == 1 || !f.Any()):
		return roomsReply(statusLine(v, found[0], today), found), nil, port.ReasonNone // 1
	case len(found) == 1:
		// The one room described is taken: say so, and offer what's free.
		reply := othersFree(v, statusLine(v, found[0], today), property, found, scope, f.MoveIn)
		reply.Rooms, reply.TotalRooms = append(found, reply.Rooms...), reply.TotalRooms+1
		return reply, nil, port.ReasonNone // 1
	case len(free) == 0 && !f.Any():
		return port.Reply{Text: nothingFree(v, property, found, today)}, nil, port.ReasonNone // 9
	case len(free) == 0:
		text := v.say(phNoneFree, about)
		if soon := freesUp(v, found, today); soon != "" {
			text += " " + soon
		}
		return othersFree(v, text, property, found, scope, f.MoveIn), nil, port.ReasonNone // 5
	case len(found) <= maxFew:
		free, taken := splitFree(found, f.MoveIn)
		reply := roomsReply(v.say(phFew, about, len(found), len(free)), nil)
		reply.Rooms, reply.TotalRooms = append(free, taken...), len(found)
		return reply, nil, port.ReasonNone // 3
	default:
		text := v.say(phMany, about, len(free))
		if len(free) > port.MaxListed {
			text = v.say(phManyCapped, about, len(free), port.MaxListed)
		}
		reply := roomsReply(text, free)
		if f.RoomType == "" && f.Bedrooms == nil {
			reply.QuickReplies = kindButtons(v, property, free)
		}
		return reply, nil, port.ReasonNone // 4
	}
}

// byNumber answers about rooms the message names by number: in the property
// asked about if there's one, else anywhere.
func byNumber(v Voice, rooms []port.RoomInfo, f port.Filters, today time.Time) (port.Reply, port.Reason) {
	named := func(property string) []port.RoomInfo {
		return slices.DeleteFunc(slices.Clone(rooms), func(r port.RoomInfo) bool {
			return !slices.Contains(f.RoomNumbers, strings.ToUpper(r.Number)) || (property != "" && r.PropertyName != property)
		})
	}
	found := named(f.Property)
	if len(found) == 0 && f.Property != "" {
		found = named("")
	}
	if len(found) > 0 {
		var lines []string
		if len(found) > 1 && len(f.RoomNumbers) == 1 {
			lines = append(lines, v.say(phInProperties, f.RoomNumbers[0], len(found))) // 2
		}
		for _, r := range found {
			lines = append(lines, statusLine(v, r, today))
		}
		// A room not for rent is named, but not shown.
		shown := slices.DeleteFunc(slices.Clone(found), func(r port.RoomInfo) bool { return !r.ForRent() })
		return roomsReply(strings.Join(lines, "\n"), shown), port.ReasonNone // 1, 2
	}

	in := ""
	if f.Property != "" {
		in = v.pick(" ใน ", " at ") + f.Property
	}
	text := v.say(phNotFound, strings.Join(f.RoomNumbers, ", "), in) // 7
	if f.Property == "" {
		return port.Reply{Text: text}, port.ReasonNotFound
	}
	free := slices.DeleteFunc(slices.Clone(rooms), func(r port.RoomInfo) bool { return r.PropertyName != f.Property || !r.Available() })
	if len(free) == 0 {
		return port.Reply{Text: text}, port.ReasonNotFound
	}
	return roomsReply(text+"\n"+v.say(phPropertyHasFree, f.Property), free), port.ReasonNotFound
}

// matches is whether a room has what was asked for, apart from the conditions
// skipped.
func matches(r port.RoomInfo, f port.Filters, skip []string) bool {
	use := func(c string) bool { return has(f, c) && !slices.Contains(skip, c) }
	if use("bedrooms") {
		if f.RoomType != "" && r.Type != f.RoomType {
			return false
		}
		if f.Bedrooms != nil && bedroomsOf(r) != *f.Bedrooms {
			return false
		}
	}
	if use("size") && !sizeFits(r, *f.SizeSqm) {
		return false
	}
	if use("floor") {
		floor := floorOf(r)
		if floor < 0 || (f.FloorMin != nil && floor < *f.FloorMin) || (f.FloorMax != nil && floor > *f.FloorMax) {
			return false
		}
	}
	if use("rent") {
		if r.Rent == nil || (f.RentMin != nil && *r.Rent < *f.RentMin) || (f.RentMax != nil && *r.Rent > *f.RentMax) {
			return false
		}
	}
	return true
}

// has is whether the message gave a condition.
func has(f port.Filters, condition string) bool {
	switch condition {
	case "bedrooms":
		return f.RoomType != "" || f.Bedrooms != nil
	case "size":
		return f.SizeSqm != nil
	case "floor":
		return f.FloorMin != nil || f.FloorMax != nil
	case "rent":
		return f.RentMin != nil || f.RentMax != nil
	}
	return false
}

// nearest offers the rooms that fit once some conditions were dropped: free
// ones first, then the closest in rent or size to what was asked.
func nearest(v Voice, found []port.RoomInfo, f port.Filters, relaxed []string, today time.Time) port.Reply {
	// A room that doesn't say comes last.
	distance := func(r port.RoomInfo) float64 {
		switch {
		case slices.Contains(relaxed, "rent"):
			if r.Rent == nil {
				return math.Inf(1)
			}
			return math.Abs(float64(*r.Rent) - float64(wantedRent(f)))
		case slices.Contains(relaxed, "size"):
			if r.SizeSqm == nil {
				return math.Inf(1)
			}
			return math.Abs(*r.SizeSqm - *f.SizeSqm)
		}
		return 0
	}
	slices.SortStableFunc(found, func(a, b port.RoomInfo) int {
		if freeBy(a, f.MoveIn) != freeBy(b, f.MoveIn) {
			if freeBy(a, f.MoveIn) {
				return -1
			}
			return 1
		}
		return cmp.Compare(distance(a), distance(b))
	})
	shown := found[:min(len(found), maxFew)]
	text := v.say(phNearest) + "\n" + statusLine(v, shown[0], today)
	return port.Reply{Text: text, Rooms: shown, TotalRooms: len(shown)}
}

// wantedRent is the middle of the rent asked for, in satang.
func wantedRent(f port.Filters) int64 {
	switch {
	case f.RentAbout != nil:
		return *f.RentAbout
	case f.RentMin != nil && f.RentMax != nil:
		return (*f.RentMin + *f.RentMax) / 2
	case f.RentMax != nil:
		return *f.RentMax
	case f.RentMin != nil:
		return *f.RentMin
	}
	return 0
}

// othersFree adds the free rooms in scope, other than those found, to a text
// saying the rooms found are taken.
func othersFree(v Voice, text, property string, found, scope []port.RoomInfo, moveIn *time.Time) port.Reply {
	others := slices.DeleteFunc(slices.Clone(scope), func(r port.RoomInfo) bool {
		return !freeBy(r, moveIn) || slices.ContainsFunc(found, func(f port.RoomInfo) bool { return f.ID == r.ID })
	})
	if len(others) == 0 {
		return port.Reply{Text: text}
	}
	where := v.say(phOtherFree)
	if property != "" {
		where = v.say(phOtherFreeIn, property)
	}
	return roomsReply(text+"\n"+where, others)
}

// preferExact keeps the rooms at exactly the rent or size given, if there are
// any: someone quoting "12,000" means that room, not the one at 11,500.
func preferExact(found []port.RoomInfo, f port.Filters) []port.RoomInfo {
	keep := func(exact func(port.RoomInfo) bool) {
		if narrowed := slices.DeleteFunc(slices.Clone(found), func(r port.RoomInfo) bool { return !exact(r) }); len(narrowed) > 0 {
			found = narrowed
		}
	}
	if f.RentAbout != nil {
		keep(func(r port.RoomInfo) bool { return r.Rent != nil && *r.Rent == *f.RentAbout })
	}
	if f.SizeSqm != nil {
		keep(func(r port.RoomInfo) bool { return r.SizeSqm != nil && math.Abs(*r.SizeSqm-*f.SizeSqm) < 0.5 })
	}
	return found
}

// freeBy is whether a room can be moved into by a date: free now, or freeing
// up by then. Without a date, it's whether it's free now.
func freeBy(r port.RoomInfo, moveIn *time.Time) bool {
	if moveIn == nil {
		return r.Available()
	}
	switch r.Status {
	case "available":
		return r.AvailableFrom == nil || !r.AvailableFrom.After(*moveIn)
	case "occupied", "maintenance":
		return r.AvailableFrom != nil && !r.AvailableFrom.After(*moveIn)
	}
	return false
}
