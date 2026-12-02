package roomsearch

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
)

// professional is the voice the answers were first written in.
var professional = Voice{Female: true}

func ptr[T any](v T) *T { return &v }

func baht(b int64) *int64 { return ptr(b * 100) }

func TestReadFilters(t *testing.T) {
	rooms := []port.RoomInfo{{Number: "A202"}, {Number: "301"}, {Number: "5"}, {Number: "1201"}}
	type want struct {
		numbers            []string
		kind               string
		bedrooms           *int
		size               *float64
		floorMin, floorMax *int
		rentMin, rentMax   *int64
		rentAbout          *int64
	}
	for message, w := range map[string]want{
		"ไอดีโอ 1 นอน 12,000 ยังว่างมั้ยคะ":       {bedrooms: ptr(1), rentMin: baht(10800), rentMax: baht(13200), rentAbout: baht(12000)},
		"สตูดิโอที่สาทร ชั้น 20 กว่าๆ ยังอยู่ไหม": {kind: "studio", floorMin: ptr(20), floorMax: ptr(29)},
		"ideo 28 ตร.ม. ยังว่างไหม":                {size: ptr(28.0)},
		"a202 ว่างไหม":          {numbers: []string{"A202"}},
		"A202ว่างไหมคะ":         {numbers: []string{"A202"}},
		"ห้อง 301 ราคาเท่าไหร่": {numbers: []string{"301"}},
		"ห้อง 5 ว่างไหม":        {numbers: []string{"5"}},
		"ห้อง 1 นอน":            {bedrooms: ptr(1)}, // a count, not room 1
		"ห้อง 1201 ว่างไหม":     {numbers: []string{"1201"}},
		"1201 ยังอยู่ไหม":       {numbers: []string{"1201"}}, // a room, not a rent
		"งบ 9000":               {rentMax: baht(9000)},
		"ไม่เกิน 9 พัน":         {rentMax: baht(9000)},
		"งบหมื่นนึง":            {rentMax: baht(10000)},
		"หมื่นสองยังว่างไหม":    {rentMin: baht(10800), rentMax: baht(13200), rentAbout: baht(12000)},
		"ห้องสองหมื่น":          {rentMin: baht(18000), rentMax: baht(22000), rentAbout: baht(20000)},
		"ห้อง 8-10k":            {rentMin: baht(8000), rentMax: baht(10000)},
		"8,000 - 12,000 บาท":    {rentMin: baht(8000), rentMax: baht(12000)},
		"ตั้งแต่ 15000":         {rentMin: baht(15000)},
		"2 ห้องนอน ชั้น 12":     {bedrooms: ptr(2), floorMin: ptr(12), floorMax: ptr(12)},
		"ชั้น 10 ขึ้นไป":        {floorMin: ptr(10)},
		"เพนต์เฮาส์ 3 ห้องนอน":  {kind: "penthouse", bedrooms: ptr(3)},
		"มีห้องว่างไหม":         {},
		"ห้อง 12 ตร.ม. ชั้น 3":  {size: ptr(12.0), floorMin: ptr(3), floorMax: ptr(3)}, // small numbers aren't rents
	} {
		f := ReadFilters(message, rooms, today)
		eq := func(a, b *int64) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
		eqi := func(a, b *int) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
		eqf := func(a, b *float64) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
		if !slices.Equal(f.RoomNumbers, w.numbers) || f.RoomType != w.kind || !eqi(f.Bedrooms, w.bedrooms) || !eqf(f.SizeSqm, w.size) ||
			!eqi(f.FloorMin, w.floorMin) || !eqi(f.FloorMax, w.floorMax) || !eq(f.RentMin, w.rentMin) || !eq(f.RentMax, w.rentMax) || !eq(f.RentAbout, w.rentAbout) {
			t.Errorf("%q: got numbers %v kind %q bedrooms %v size %v floor %v-%v rent %v-%v", message,
				f.RoomNumbers, f.RoomType, deref(f.Bedrooms), deref(f.SizeSqm), deref(f.FloorMin), deref(f.FloorMax), deref(f.RentMin), deref(f.RentMax))
		}
	}
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

var today = time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)

func room(project, number, kind, status string, rent int64) port.RoomInfo {
	return port.RoomInfo{ID: uuid.New(), ProjectName: project, Number: number, Type: kind, Status: status, Rent: baht(rent)}
}

func numbers(r port.Reply) string {
	var out []string
	for _, room := range r.Rooms {
		out = append(out, room.Number)
	}
	return strings.Join(out, ",")
}

func TestSearch(t *testing.T) {
	soon := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	ideoTaken := room("Ideo", "B305", "two_bedroom", "occupied", 20000)
	ideoTaken.AvailableFrom = &soon
	ideoTaken2 := room("Ideo", "B306", "two_bedroom", "reserved", 21000)
	rooms := []port.RoomInfo{
		room("Ideo", "A101", "studio", "available", 8500), room("Ideo", "A202", "one_bedroom", "available", 12000),
		room("Ideo", "A203", "one_bedroom", "available", 12500), ideoTaken, ideoTaken2,
		room("Ideo", "A204", "one_bedroom", "maintenance", 12000), room("Ideo", "A205", "studio", "available", 9000),
		room("Sathon", "301", "studio", "available", 9000), room("Asok", "301", "studio", "occupied", 9500),
		room("Asok", "999", "studio", "unlisted", 9000), room("Empty", "1", "studio", "occupied", 9000),
	}
	rooms[0].SizeSqm, rooms[1].SizeSqm = ptr(24.0), ptr(30.0)
	rooms[1].Floor, rooms[2].Floor = "21", "8"

	for name, tc := range map[string]struct {
		f       port.Filters
		rooms   string // the cards, in order
		text    []string
		relaxed []string
		reason  port.Reason
		buttons int
	}{
		// 1. One room fits: how it is.
		"one room": {f: port.Filters{Project: "Ideo", Bedrooms: ptr(1), RentMin: baht(10800), RentMax: baht(13200), FloorMin: ptr(20), FloorMax: ptr(29)},
			rooms: "A202", text: []string{"ห้อง A202 (Ideo · 1 ห้องนอน · 12,000 บาท) ยังว่างอยู่ค่ะ"}},
		"by number":       {f: port.Filters{RoomNumbers: []string{"A202"}}, rooms: "A202", text: []string{"ห้อง A202", "ยังว่างอยู่ค่ะ"}},
		"taken by number": {f: port.Filters{RoomNumbers: []string{"B305"}}, rooms: "B305", text: []string{"มีผู้เช่าอยู่ จะว่างวันที่ 1 มกราคม 2570 ค่ะ"}},
		"reserved":        {f: port.Filters{RoomNumbers: []string{"B306"}}, rooms: "B306", text: []string{"ถูกจองแล้วค่ะ"}},
		"repairs":         {f: port.Filters{RoomNumbers: []string{"A204"}}, rooms: "A204", text: []string{"อยู่ระหว่างซ่อมแซมค่ะ"}},
		"not for rent":    {f: port.Filters{RoomNumbers: []string{"999"}}, rooms: "", text: []string{"ห้อง 999 (Asok) ไม่เปิดให้เช่าค่ะ"}},
		// 2. A number in two projects.
		"two projects":      {f: port.Filters{RoomNumbers: []string{"301"}}, rooms: "301,301", text: []string{"ห้อง 301 มี 2 โครงการค่ะ", "(Sathon · สตูดิโอ · 9,000 บาท) ยังว่างอยู่", "(Asok · สตูดิโอ · 9,500 บาท) มีผู้เช่าอยู่"}},
		"number in project": {f: port.Filters{Project: "Asok", RoomNumbers: []string{"301"}}, rooms: "301", text: []string{"(Asok"}},
		// A price given picks the room at it exactly, over those near it.
		"exact price": {f: port.Filters{Project: "Ideo", Bedrooms: ptr(1), RentMin: baht(10800), RentMax: baht(13200), RentAbout: baht(12500)}, rooms: "A203", text: []string{"ห้อง A203"}},
		"exact size":  {f: port.Filters{Project: "Ideo", SizeSqm: ptr(30.0)}, rooms: "A202", text: []string{"ห้อง A202"}},
		// The one room described is taken: the free ones are offered too.
		"one taken": {f: port.Filters{Project: "Ideo", Bedrooms: ptr(2), RentMax: baht(20000)}, rooms: "B305,A101,A205,A202,A203",
			text: []string{"ห้อง B305", "มีผู้เช่าอยู่ จะว่างวันที่", "ตอนนี้ Ideo มีห้องว่างแบบอื่นดังนี้ค่ะ"}},
		// 3. Two or three fit.
		"a few": {f: port.Filters{Project: "Ideo", Bedrooms: ptr(1)}, rooms: "A202,A203,A204", text: []string{"Ideo 1 ห้องนอน มี 3 ห้อง ว่าง 2 ห้องค่ะ"}},
		// 4. Many fit: the free ones, and buttons by kind.
		"many": {f: port.Filters{Project: "Ideo"}, rooms: "A101,A205,A202,A203", text: []string{"Ideo ยังมีห้องว่าง 4 ห้องค่ะ"}, buttons: 2},
		// 5. Those that fit are all taken.
		"none of them free": {f: port.Filters{Project: "Ideo", Bedrooms: ptr(2)}, rooms: "A101,A205,A202,A203",
			text: []string{"Ideo 2 ห้องนอน ไม่มีห้องว่างแล้วค่ะ ห้องที่จะว่างเร็วที่สุดคือห้อง B305 วันที่ 1 มกราคม 2570 ค่ะ", "ตอนนี้ Ideo มีห้องว่างแบบอื่นดังนี้ค่ะ"}},
		// 6. Nothing fits it all: the nearest, free first.
		"nearest": {f: port.Filters{Project: "Ideo", Bedrooms: ptr(1), RentMin: baht(9000), RentMax: baht(11000), RentAbout: baht(10000)}, rooms: "A202,A203,A204",
			text: []string{"ไม่พบห้องที่ตรงทุกข้อค่ะ", "ห้อง A202"}, relaxed: []string{"rent"}},
		"nearest by size": {f: port.Filters{Project: "Ideo", RoomType: "studio", SizeSqm: ptr(40.0)}, rooms: "A101,A205",
			text: []string{"ห้อง A101"}, relaxed: []string{"size"}},
		// 7. A number nobody has.
		"unknown number": {f: port.Filters{Project: "Sathon", RoomNumbers: []string{"777"}}, rooms: "301",
			text: []string{"ไม่พบห้อง 777 ใน Sathon ค่ะ เดี๋ยวเจ้าหน้าที่ตรวจสอบให้นะคะ", "ตอนนี้ Sathon มีห้องว่างดังนี้ค่ะ"}, reason: port.ReasonNotFound},
		"unknown anywhere": {f: port.Filters{RoomNumbers: []string{"777"}}, rooms: "", text: []string{"ไม่พบห้อง 777 ค่ะ"}, reason: port.ReasonNotFound},
		// 8. Which project?
		"which project": {f: port.Filters{}, rooms: "", text: []string{"สอบถามโครงการไหนคะ"}, buttons: 4},
		// 9. Nothing free.
		"nothing free": {f: port.Filters{Project: "Empty"}, rooms: "1", text: []string{"ห้อง 1 (Empty"}},
		// Across every project when only the kind is given.
		"kind anywhere": {f: port.Filters{RoomType: "studio", RentMax: baht(9000)}, rooms: "A101,A205,301", text: []string{"สตูดิโอ ไม่เกิน 9,000 บาท ยังมีห้องว่าง 3 ห้องค่ะ"}},
	} {
		reply, relaxed, reason := Search(rooms, tc.f, today, professional)
		if numbers(reply) != tc.rooms || !slices.Equal(relaxed, tc.relaxed) || reason != tc.reason || len(reply.QuickReplies) != tc.buttons {
			t.Errorf("%s: rooms %q (want %q), relaxed %v, reason %q, %d buttons\n%s", name, numbers(reply), tc.rooms, relaxed, reason, len(reply.QuickReplies), reply.Text)
		}
		for _, want := range tc.text {
			if !strings.Contains(reply.Text, want) {
				t.Errorf("%s: %q lacks %q", name, reply.Text, want)
			}
		}
	}

	// A project with nothing free says so, and when one frees up.
	empty := []port.RoomInfo{ideoTaken, ideoTaken2, room("Other", "1", "studio", "available", 9000)}
	reply, _, _ := Search(empty, port.Filters{Project: "Ideo"}, today, professional)
	if reply.Text != "ตอนนี้ Ideo ยังไม่มีห้องว่างค่ะ ห้องที่จะว่างเร็วที่สุดคือห้อง B305 วันที่ 1 มกราคม 2570 ค่ะ" || len(reply.Rooms) != 0 {
		t.Errorf("nothing free in a project: %q", reply.Text)
	}
	if reply, _, _ := Search(nil, port.Filters{}, today, professional); reply.Text != "ตอนนี้ยังไม่มีห้องว่างค่ะ" {
		t.Errorf("no rooms: %q", reply.Text)
	}
	// It never reorders the caller's rooms.
	if rooms[0].Number != "A101" || rooms[3].Number != "B305" {
		t.Error("search changed the list it was given")
	}
	// The buttons send a message that reads back as that kind.
	reply, _, _ = Search(rooms, port.Filters{Project: "Ideo"}, today, professional)
	if reply.QuickReplies[0] != (port.QuickReply{Label: "สตูดิโอ", Text: "Ideo สตูดิโอ ยังว่างไหม"}) {
		t.Errorf("buttons: %+v", reply.QuickReplies)
	}
	if f := ReadFilters(reply.QuickReplies[1].Text, rooms, time.Now()); f.Bedrooms == nil || *f.Bedrooms != 1 {
		t.Errorf("a button's message should read as its kind: %+v", f)
	}

	// A long list is cut to what a reply holds.
	var many []port.RoomInfo
	for range port.MaxListed + 4 {
		many = append(many, room("A", "1", "studio", "available", 9000))
	}
	reply, _, _ = Search(many, port.Filters{}, today, professional)
	if len(reply.Rooms) != port.MaxListed || reply.TotalRooms != port.MaxListed+4 || !strings.Contains(reply.Text, "แสดง 10 ห้องที่ราคาถูกที่สุด") {
		t.Errorf("long list: %d shown of %d, %q", len(reply.Rooms), reply.TotalRooms, reply.Text)
	}
}

func TestStatusLine(t *testing.T) {
	soon := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	r := room("Ideo", "A202", "one_bedroom", "available", 12000)
	r.AvailableFrom = &soon
	if got := statusLine(professional, r, today); got != "ห้อง A202 (Ideo · 1 ห้องนอน · 12,000 บาท) ว่างตั้งแต่วันที่ 1 มกราคม 2570 ค่ะ" {
		t.Errorf("free later: %q", got)
	}
	if got := formatBaht(123456700); got != "1,234,567" {
		t.Errorf("baht: %q", got)
	}
}

func TestVoices(t *testing.T) {
	r := room("Ideo", "A202", "one_bedroom", "available", 12000)
	soon := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	taken := room("Ideo", "B305", "two_bedroom", "occupied", 20000)
	taken.AvailableFrom = &soon
	for name, tc := range map[string]struct {
		voice       Voice
		free, owned string
	}{
		"professional woman": {Voice{Female: true}, "ยังว่างอยู่ค่ะ", "มีผู้เช่าอยู่ จะว่างวันที่ 1 มกราคม 2570 ค่ะ"},
		"professional man":   {Voice{}, "ยังว่างอยู่ครับ", "มีผู้เช่าอยู่ จะว่างวันที่ 1 มกราคม 2570 ครับ"},
		"friendly woman":     {Voice{Friendly: true, Female: true}, "ยังว่างอยู่เลยค่ะ ✨", "ตอนนี้มีผู้เช่าอยู่ แต่จะว่างวันที่ 1 มกราคม 2570 นะคะ"},
		"friendly man":       {Voice{Friendly: true}, "ยังว่างอยู่เลยครับ ✨", "ตอนนี้มีผู้เช่าอยู่ แต่จะว่างวันที่ 1 มกราคม 2570 นะครับ"},
	} {
		if got := statusLine(tc.voice, r, today); !strings.HasSuffix(got, tc.free) {
			t.Errorf("%s: %q lacks %q", name, got, tc.free)
		}
		if got := statusLine(tc.voice, taken, today); !strings.HasSuffix(got, tc.owned) {
			t.Errorf("%s: %q lacks %q", name, got, tc.owned)
		}
	}
	// Every answer is worded in every voice, with its particle for a woman or a man.
	rooms := []port.RoomInfo{r, taken, room("Ideo", "A203", "one_bedroom", "available", 12500), room("Ideo", "A204", "studio", "available", 9000), room("Sathon", "1", "studio", "available", 9000)}
	for _, p := range entity.Personas {
		v := VoiceOf(p)
		if v.Friendly != p.Friendly || v.Female != p.Female {
			t.Errorf("%s: %+v", p.Name, v)
		}
		for _, f := range []port.Filters{{Project: "Ideo"}, {}, {RoomNumbers: []string{"B305"}}, {RoomNumbers: []string{"999"}, Project: "Ideo"}, {Project: "Ideo", RoomType: "penthouse"}} {
			reply, _, _ := Search(rooms, f, today, v)
			wrong := "ครับ"
			if !p.Female {
				wrong = "ค่ะ"
			}
			if reply.Text == "" || strings.Contains(reply.Text, wrong) || strings.Contains(reply.Text, "{") || strings.Contains(reply.Text, "%") {
				t.Errorf("%s, %+v: %q", p.Name, f, reply.Text)
			}
		}
	}
}

func TestMoveIn(t *testing.T) {
	jan := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	feb := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	dec := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	rooms := []port.RoomInfo{
		{ID: uuid.New(), ProjectName: "P", Number: "1", Type: "studio", Status: "occupied", AvailableFrom: &dec},
		{ID: uuid.New(), ProjectName: "P", Number: "2", Type: "studio", Status: "occupied", AvailableFrom: &feb},
		{ID: uuid.New(), ProjectName: "P", Number: "3", Type: "studio", Status: "reserved"},
	}
	reply, _, _ := Search(rooms, port.Filters{Project: "P", RoomType: "studio", MoveIn: &jan}, today, professional)
	if !strings.HasPrefix(reply.Text, "สำหรับเข้าอยู่วันที่ ") || !strings.Contains(reply.Text, "ว่าง 1 ห้อง") {
		t.Errorf("move in: %q", reply.Text)
	}
	if closed := Close(professional, reply, &jan); !strings.HasSuffix(closed.Text, "สนใจนัดเข้าชมห้องไหมคะ") {
		t.Errorf("close: %q", closed.Text)
	}
	if f := ReadFilters("จะเข้าอยู่ 1 ม.ค. 70 งบ 12000", nil, today); f.MoveIn == nil || !f.MoveIn.Equal(jan) || f.RentMax == nil || *f.RentMax != 1200000 {
		t.Errorf("read: %+v", f)
	}
}
