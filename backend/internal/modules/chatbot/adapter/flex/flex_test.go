package flex

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/port"
)

func ptr[T any](v T) *T { return &v }

func room(number, status string) port.RoomInfo {
	return port.RoomInfo{
		ID: uuid.New(), PropertyName: "สาทร สกาย", Building: "A", Floor: "2", Number: number, Type: "studio", Status: status,
		SizeSqm: ptr(28.5), Rent: ptr[int64](850000), PhotoURL: "https://img.example.com/a.jpg",
	}
}

func decode(t *testing.T, s string) obj {
	t.Helper()
	var m obj
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, s)
	}
	return m
}

func TestRooms(t *testing.T) {
	free := room("205", "available")
	free.AvailableFrom = ptr(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	taken := room("3001", "occupied")
	taken.PhotoURL = ""
	data, err := Rooms(port.Reply{Text: "พบห้องว่าง 2 ห้องค่ะ", Rooms: []port.RoomInfo{free, taken}})
	if err != nil {
		t.Fatal(err)
	}
	m := decode(t, data)
	contents := m["contents"].(obj)
	bubbles := contents["contents"].([]any)
	if m["type"] != "flex" || m["altText"] != "พบห้องว่าง 2 ห้องค่ะ" || contents["type"] != "carousel" || len(bubbles) != 2 {
		t.Fatalf("message: %s", data)
	}
	for _, want := range []string{
		`"สาทร สกาย"`, `ห้อง 205 · ตึก A · ชั้น 2`, `สตูดิโอ · 28.5 ตร.ม.`, `฿8,500/เดือน`, `ว่างตั้งแต่ 1 มกราคม 2570`,
		`"url":"https://img.example.com/a.jpg"`, `"aspectRatio":"4:3"`, `ขอรายละเอียดห้อง 205 ที่ สาทร สกาย`, `"type":"message"`,
	} {
		if !strings.Contains(data, want) {
			t.Errorf("message lacks %s", want)
		}
	}
	// A room that's taken says so, and a room without a photo has no hero image.
	second := bubbles[1].(obj)
	if _, hero := second["hero"]; hero || !strings.Contains(data, "มีผู้เช่า") {
		t.Errorf("second card: %v", second)
	}
	if _, hero := bubbles[0].(obj)["hero"]; !hero {
		t.Error("the first card should have its photo")
	}
}

func TestLimits(t *testing.T) {
	if data, err := Rooms(port.Reply{Text: "x"}); data != "" || err != nil {
		t.Errorf("no rooms: %q %v", data, err)
	}
	var many []port.RoomInfo
	for range 15 {
		many = append(many, room("1", "available"))
	}
	data, err := Rooms(port.Reply{Text: strings.Repeat("ก", 3000), Rooms: many})
	if err != nil {
		t.Fatal(err)
	}
	m := decode(t, data)
	if n := len(m["contents"].(obj)["contents"].([]any)); n != maxBubbles {
		t.Errorf("%d bubbles, LINE allows %d", n, maxBubbles)
	}
	if n := len([]rune(m["altText"].(string))); n > maxAltText {
		t.Errorf("alt text is %d characters", n)
	}
	// A photo LINE can't fetch securely is left out rather than failing the message.
	plain := room("1", "available")
	plain.PhotoURL = "http://img.example.com/a.jpg"
	if data, _ := Rooms(port.Reply{Rooms: []port.RoomInfo{plain}}); strings.Contains(data, "hero") {
		t.Error("a non-https photo should not be sent")
	}
	if got := thousands(1234567); got != "1,234,567" || thousands(999) != "999" {
		t.Errorf("thousands: %s", got)
	}
}
