package roomsearch

import (
	"slices"
	"strings"
	"time"

	"rental-management/backend/internal/modules/chatbot/port"
)

// maxPhotos is how many photos one reply sends: an image carousel's limit.
const maxPhotos = 10

// Where says where a project is, with a map pin when it has one. Without a
// project, and with several, it asks which.
func Where(v Voice, rooms []port.RoomInfo, project string) (port.Reply, port.Reason) {
	forRent := slices.DeleteFunc(slices.Clone(rooms), func(r port.RoomInfo) bool { return !r.ForRent() })
	projects := projectsOf(forRent)
	if project == "" && len(projects) == 1 {
		project = projects[0]
	}
	if project == "" {
		if len(projects) == 0 {
			return port.Reply{Text: v.say(phNoFree)}, port.ReasonNone
		}
		return whichProject(v, forRent, projects, v.pick("ขอแผนที่ %s", "Where is %s?")), port.ReasonNone
	}
	at := slices.IndexFunc(rooms, func(r port.RoomInfo) bool { return r.ProjectName == project })
	if at < 0 {
		return port.Reply{Text: v.say(phNoLocation, project)}, port.ReasonNoLocation
	}
	r := rooms[at]
	var reply port.Reply
	switch {
	case r.Latitude != nil && r.Longitude != nil:
		text := v.say(phLocationPin, project)
		if r.Address != "" {
			text = v.say(phLocation, project, r.Address)
		}
		reply = port.Reply{Text: text, Location: &port.Location{Title: project, Address: r.Address, Latitude: *r.Latitude, Longitude: *r.Longitude}}
	case r.Address != "":
		reply = port.Reply{Text: v.say(phLocation, project, r.Address)}
	default:
		return port.Reply{Text: v.say(phNoLocation, project)}, port.ReasonNoLocation
	}
	reply.Text += " " + v.say(phClose)
	return reply, port.ReasonNone
}

// Photos sends the photos of the room a message names. found is false when it
// names none: then the rooms' cards, which carry a photo each, do instead.
func Photos(v Voice, rooms []port.RoomInfo, f port.Filters) (reply port.Reply, reason port.Reason, found bool) {
	if len(f.RoomNumbers) == 0 {
		return port.Reply{}, port.ReasonNone, false
	}
	named := func(r port.RoomInfo) bool {
		return r.ForRent() && slices.Contains(f.RoomNumbers, strings.ToUpper(r.Number))
	}
	at := slices.IndexFunc(rooms, func(r port.RoomInfo) bool { return named(r) && (f.Project == "" || r.ProjectName == f.Project) })
	if at < 0 {
		at = slices.IndexFunc(rooms, named)
	}
	if at < 0 {
		return port.Reply{}, port.ReasonNone, false
	}
	r := rooms[at]
	if len(r.Photos) == 0 {
		return port.Reply{Text: v.say(phNoPhotos, r.Number)}, port.ReasonNoPhotos, true
	}
	photos := r.Photos[:min(len(r.Photos), maxPhotos)]
	return port.Reply{Text: v.say(phPhotos, r.Number, len(photos)) + " " + v.say(phClose), Photos: photos}, port.ReasonNone, true
}

// Others shows free rooms in projects other than the one talked about, the
// ones in the same district first: "ขอดูโครงการอื่น", or "ได้" to the bot's offer.
func Others(v Voice, rooms []port.RoomInfo, except string, moveIn *time.Time) port.Reply {
	free := slices.DeleteFunc(slices.Clone(rooms), func(r port.RoomInfo) bool {
		return !r.ForRent() || r.ProjectName == except || !freeBy(r, moveIn)
	})
	if len(free) == 0 {
		return port.Reply{Text: v.say(phOthersNone)}
	}
	text := v.say(phOthersAny)
	if near := slices.DeleteFunc(slices.Clone(free), func(r port.RoomInfo) bool { return !sameDistrict(rooms, except, r) }); len(near) > 0 {
		free, text = near, v.say(phOthersNear)
	}
	return roomsReply(text, free)
}

// sameDistrict is whether a room is in the same district or sub-district as a
// project, by its address ("เขตสาทร", "แขวงยานนาวา").
func sameDistrict(rooms []port.RoomInfo, project string, r port.RoomInfo) bool {
	at := slices.IndexFunc(rooms, func(o port.RoomInfo) bool { return o.ProjectName == project })
	if at < 0 {
		return false
	}
	for _, mark := range []string{"เขต", "แขวง", "อำเภอ", "ตำบล"} {
		if a, b := after(rooms[at].Address, mark), after(r.Address, mark); a != "" && a == b {
			return true
		}
	}
	return false
}

// after is the word that follows a marker in an address: "สาทร" in "... เขตสาทร กรุงเทพ".
func after(address, mark string) string {
	_, rest, found := strings.Cut(address, mark)
	if !found {
		return ""
	}
	return strings.TrimSpace(strings.SplitN(strings.TrimSpace(rest), " ", 2)[0])
}
