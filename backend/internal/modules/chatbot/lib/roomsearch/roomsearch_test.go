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

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

var today = time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)

func room(property, number, kind, status string, rent int64) port.RoomInfo {
	return port.RoomInfo{ID: uuid.New(), PropertyName: property, Number: number, Type: kind, Status: status, Rent: baht(rent)}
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
		"one room": {f: port.Filters{Property: "Ideo", Bedrooms: ptr(1), RentMin: baht(10800), RentMax: baht(13200), FloorMin: ptr(20), FloorMax: ptr(29)},
			rooms: "A202", text: []string{"ห้อง A202 (Ideo · 1 ห้องนอน · 12,000 บาท) ยังว่างอยู่ค่ะ"}},
		"by number":       {f: port.Filters{RoomNumbers: []string{"A202"}}, rooms: "A202", text: []string{"ห้อง A202", "ยังว่างอยู่ค่ะ"}},
		"taken by number": {f: port.Filters{RoomNumbers: []string{"B305"}}, rooms: "B305", text: []string{"มีผู้เช่าอยู่ จะว่างวันที่ 1 มกราคม 2570 ค่ะ"}},
		"reserved":        {f: port.Filters{RoomNumbers: []string{"B306"}}, rooms: "B306", text: []string{"ถูกจองแล้วค่ะ"}},
		"repairs":         {f: port.Filters{RoomNumbers: []string{"A204"}}, rooms: "A204", text: []string{"อยู่ระหว่างซ่อมแซมค่ะ"}},
		"not for rent":    {f: port.Filters{RoomNumbers: []string{"999"}}, rooms: "", text: []string{"ห้อง 999 (Asok) ไม่เปิดให้เช่าค่ะ"}},
		// 2. A number in two properties.
		"two properties":     {f: port.Filters{RoomNumbers: []string{"301"}}, rooms: "301,301", text: []string{"ห้อง 301 มี 2 โครงการค่ะ", "(Sathon · สตูดิโอ · 9,000 บาท) ยังว่างอยู่", "(Asok · สตูดิโอ · 9,500 บาท) มีผู้เช่าอยู่"}},
		"number in property": {f: port.Filters{Property: "Asok", RoomNumbers: []string{"301"}}, rooms: "301", text: []string{"(Asok"}},
		// A price given picks the room at it exactly, over those near it.
		"exact price": {f: port.Filters{Property: "Ideo", Bedrooms: ptr(1), RentMin: baht(10800), RentMax: baht(13200), RentAbout: baht(12500)}, rooms: "A203", text: []string{"ห้อง A203"}},
		"exact size":  {f: port.Filters{Property: "Ideo", SizeSqm: ptr(30.0)}, rooms: "A202", text: []string{"ห้อง A202"}},
		// The one room described is taken: the free ones are offered too.
		"one taken": {f: port.Filters{Property: "Ideo", Bedrooms: ptr(2), RentMax: baht(20000)}, rooms: "B305,A101,A205,A202,A203",
			text: []string{"ห้อง B305", "มีผู้เช่าอยู่ จะว่างวันที่", "ตอนนี้ Ideo มีห้องว่างแบบอื่นดังนี้ค่ะ"}},
		// 3. Two or three fit.
		"a few": {f: port.Filters{Property: "Ideo", Bedrooms: ptr(1)}, rooms: "A202,A203,A204", text: []string{"Ideo 1 ห้องนอน มี 3 ห้อง ว่าง 2 ห้องค่ะ"}},
		// 4. Many fit: the free ones, and buttons by kind.
		"many": {f: port.Filters{Property: "Ideo"}, rooms: "A101,A205,A202,A203", text: []string{"Ideo ยังมีห้องว่าง 4 ห้องค่ะ"}, buttons: 2},
		// 5. Those that fit are all taken.
		"none of them free": {f: port.Filters{Property: "Ideo", Bedrooms: ptr(2)}, rooms: "A101,A205,A202,A203",
			text: []string{"Ideo 2 ห้องนอน ไม่มีห้องว่างแล้วค่ะ ห้องที่จะว่างเร็วที่สุดคือห้อง B305 วันที่ 1 มกราคม 2570 ค่ะ", "ตอนนี้ Ideo มีห้องว่างแบบอื่นดังนี้ค่ะ"}},
		// 6. Nothing fits it all: the nearest, free first.
		"nearest": {f: port.Filters{Property: "Ideo", Bedrooms: ptr(1), RentMin: baht(9000), RentMax: baht(11000), RentAbout: baht(10000)}, rooms: "A202,A203,A204",
			text: []string{"ไม่พบห้องที่ตรงทุกข้อค่ะ", "ห้อง A202"}, relaxed: []string{"rent"}},
		"nearest by size": {f: port.Filters{Property: "Ideo", RoomType: "studio", SizeSqm: ptr(40.0)}, rooms: "A101,A205",
			text: []string{"ห้อง A101"}, relaxed: []string{"size"}},
		// 7. A number nobody has.
		"unknown number": {f: port.Filters{Property: "Sathon", RoomNumbers: []string{"777"}}, rooms: "301",
			text: []string{"ไม่พบห้อง 777 ใน Sathon ค่ะ เดี๋ยวเจ้าหน้าที่ตรวจสอบให้นะคะ", "ตอนนี้ Sathon มีห้องว่างดังนี้ค่ะ"}, reason: port.ReasonNotFound},
		"unknown anywhere": {f: port.Filters{RoomNumbers: []string{"777"}}, rooms: "", text: []string{"ไม่พบห้อง 777 ค่ะ"}, reason: port.ReasonNotFound},
		// 8. Which property?
		"which property": {f: port.Filters{}, rooms: "", text: []string{"สอบถามโครงการไหนคะ"}, buttons: 4},
		// 9. Nothing free.
		"nothing free": {f: port.Filters{Property: "Empty"}, rooms: "1", text: []string{"ห้อง 1 (Empty"}},
		// Across every property when only the kind is given.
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

	// A property with nothing free says so, and when one frees up.
	empty := []port.RoomInfo{ideoTaken, ideoTaken2, room("Other", "1", "studio", "available", 9000)}
	reply, _, _ := Search(empty, port.Filters{Property: "Ideo"}, today, professional)
	if reply.Text != "ตอนนี้ Ideo ยังไม่มีห้องว่างค่ะ ห้องที่จะว่างเร็วที่สุดคือห้อง B305 วันที่ 1 มกราคม 2570 ค่ะ" || len(reply.Rooms) != 0 {
		t.Errorf("nothing free in a property: %q", reply.Text)
	}
	if reply, _, _ := Search(nil, port.Filters{}, today, professional); reply.Text != "ตอนนี้ยังไม่มีห้องว่างค่ะ" {
		t.Errorf("no rooms: %q", reply.Text)
	}
	// It never reorders the caller's rooms.
	if rooms[0].Number != "A101" || rooms[3].Number != "B305" {
		t.Error("search changed the list it was given")
	}
	// The buttons send a message that reads back as that kind.
	reply, _, _ = Search(rooms, port.Filters{Property: "Ideo"}, today, professional)
	if reply.QuickReplies[0] != (port.QuickReply{Label: "สตูดิโอ", Text: "Ideo สตูดิโอ ยังว่างไหม"}) {
		t.Errorf("buttons: %+v", reply.QuickReplies)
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
		v := VoiceOf(p, "th")
		if v.Friendly != p.Friendly || v.Female != p.Female || v.English {
			t.Errorf("%s: %+v", p.Name, v)
		}
		for _, f := range []port.Filters{{Property: "Ideo"}, {}, {RoomNumbers: []string{"B305"}}, {RoomNumbers: []string{"999"}, Property: "Ideo"}, {Property: "Ideo", RoomType: "penthouse"}} {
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
		{ID: uuid.New(), PropertyName: "P", Number: "1", Type: "studio", Status: "occupied", AvailableFrom: &dec},
		{ID: uuid.New(), PropertyName: "P", Number: "2", Type: "studio", Status: "occupied", AvailableFrom: &feb},
		{ID: uuid.New(), PropertyName: "P", Number: "3", Type: "studio", Status: "reserved"},
	}
	reply, _, _ := Search(rooms, port.Filters{Property: "P", RoomType: "studio", MoveIn: &jan}, today, professional)
	if !strings.HasPrefix(reply.Text, "สำหรับเข้าอยู่วันที่ ") || !strings.Contains(reply.Text, "ว่าง 1 ห้อง") {
		t.Errorf("move in: %q", reply.Text)
	}
	if closed := Close(professional, reply, &jan); !strings.HasSuffix(closed.Text, "สนใจนัดเข้าชมห้องไหมคะ") {
		t.Errorf("close: %q", closed.Text)
	}
}

func TestOthers(t *testing.T) {
	room := func(property, address, number string, status string) port.RoomInfo {
		return port.RoomInfo{ID: uuid.New(), PropertyName: property, Address: address, Number: number, Type: "studio", Status: status, Rent: ptr[int64](900000)}
	}
	rooms := []port.RoomInfo{
		room("สาทร สกาย", "ถนนสาทรใต้ แขวงยานนาวา เขตสาทร", "1", "available"),
		room("ริเวอร์วิว", "ถนนพระรามที่ 3 แขวงบางโพงพาง เขตยานนาวา", "2", "available"),
		room("สาทร พลาซ่า", "ถนนนราธิวาส แขวงยานนาวา เขตสาทร", "3", "available"),
		room("อโศก", "ถนนอโศก เขตวัฒนา", "4", "available"),
	}
	// Properties in the same district come first, the property talked about never.
	reply := Others(professional, rooms, "สาทร สกาย", nil)
	if len(reply.Rooms) != 1 || reply.Rooms[0].Number != "3" || !strings.Contains(reply.Text, "ใกล้เคียง") {
		t.Errorf("near: %+v", reply)
	}
	// With none near, every other property's free rooms.
	reply = Others(professional, rooms, "อโศก", nil)
	if len(reply.Rooms) != 3 || strings.Contains(reply.Text, "ใกล้เคียง") {
		t.Errorf("any: %+v", reply)
	}
	// None free elsewhere.
	if reply = Others(professional, rooms[:1], "สาทร สกาย", nil); len(reply.Rooms) != 0 || !strings.Contains(reply.Text, "ยังไม่มีห้องว่าง") {
		t.Errorf("none: %+v", reply)
	}
}

func TestEnglish(t *testing.T) {
	soon := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	r := room("Ideo", "A202", "one_bedroom", "available", 12000)
	taken := room("Ideo", "B305", "two_bedroom", "occupied", 20000)
	taken.AvailableFrom = &soon
	en := VoiceOf(entity.Personas[0], "en")
	if !en.English || VoiceOf(entity.Personas[0], "th").English || VoiceOf(entity.Personas[0], "").English {
		t.Fatal("English is for any language but Thai")
	}
	if got := statusLine(en, r, today); got != "Room A202 (Ideo · 1 bedroom · 12,000 THB) is available." {
		t.Errorf("free: %q", got)
	}
	if got := statusLine(en, taken, today); got != "Room B305 (Ideo · 2 bedrooms · 20,000 THB) is rented out until 1 Jan 2027." {
		t.Errorf("taken: %q", got)
	}
	// No Thai in any answer.
	rooms := []port.RoomInfo{r, taken, room("Ideo", "A204", "studio", "available", 9000), room("Sathon", "1", "studio", "available", 9000)}
	for _, f := range []port.Filters{{Property: "Ideo"}, {}, {RoomNumbers: []string{"B305"}}, {RoomNumbers: []string{"999"}, Property: "Ideo"}, {Property: "Ideo", RoomType: "penthouse"}, {Property: "Ideo", MoveIn: &soon}} {
		reply, _, _ := Search(rooms, f, today, en)
		reply = Close(en, reply, f.MoveIn)
		for _, c := range reply.Text {
			if c >= 0x0E00 && c <= 0x0E7F {
				t.Errorf("%+v: Thai in %q", f, reply.Text)
				break
			}
		}
	}
}
