package conversation

import (
	"slices"
	"strings"
	"testing"
	"time"

	"rental-management/backend/internal/modules/chatbot/port"
)

func TestRecent(t *testing.T) {
	var long []port.Turn
	for i := range 20 {
		long = append(long, port.Turn{FromTenant: i%2 == 0, Text: " ก "})
	}
	long = append(long, port.Turn{Text: "  "}, port.Turn{Text: strings.Repeat("ข", 900)})
	got := Recent(long)
	if len(got) != port.MaxHistory || got[0].Text != "ก" || len([]rune(got[len(got)-1].Text)) != 500 {
		t.Errorf("kept %d turns: first %q, last %d runes", len(got), got[0].Text, len([]rune(got[len(got)-1].Text)))
	}
}

func TestRecall(t *testing.T) {
	rooms := []port.RoomInfo{
		{ProjectName: "สาทร สกาย", Address: "ถนนสาทรใต้", Number: "3001", Status: "available"},
		{ProjectName: "อโศก การ์เด้น", Address: "ถนนอโศกมนตรี", Number: "2108", Status: "available"},
	}
	history := []port.Turn{
		{FromTenant: true, Text: "ที่อโศกมีห้องไหม"},
		{Text: "ห้อง 2108 (อโศก การ์เด้น) ยังว่างอยู่ค่ะ"},
		{FromTenant: true, Text: "แล้วที่สาทรล่ะ"},
		{Text: "ห้อง 3001 (สาทร สกาย) ยังว่างอยู่ค่ะ"},
	}
	today := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	// The newest turn wins.
	if got := Recall("ห้องนั้นราคาเท่าไหร่", history, rooms, rooms, today); got.Project != "สาทร สกาย" || !slices.Equal(got.Rooms, []string{"3001"}) || !got.Back {
		t.Errorf("that room: %+v", got)
	}
	if got := Recall("มีห้องอื่นไหม", history, rooms, rooms, today); got.Back {
		t.Errorf("doesn't point back: %+v", got)
	}
	if got := Recall("ห้องนั้น", nil, rooms, rooms, today); got.Project != "" || got.Rooms != nil {
		t.Errorf("nothing to recall: %+v", got)
	}
}
