package roomsearch

import (
	"slices"
	"strings"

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
		return whichProject(v, forRent, projects, "ขอแผนที่ %s"), port.ReasonNone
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
