package roomsearch

import (
	"testing"

	"rental-management/backend/internal/modules/chatbot/port"
)

func TestProjectAt(t *testing.T) {
	rooms := []port.RoomInfo{
		{ProjectName: "สาทร สกาย (ตัวอย่าง)", Address: "ถนนสาทรใต้ แขวงยานนาวา เขตสาทร กรุงเทพมหานคร"},
		{ProjectName: "ริเวอร์วิว พระราม 3 (ตัวอย่าง)", Address: "ถนนพระรามที่ 3 แขวงบางโพงพาง เขตยานนาวา กรุงเทพมหานคร"},
		{ProjectName: "อโศก การ์เด้น (ตัวอย่าง)", Address: "ถนนอโศกมนตรี แขวงคลองเตยเหนือ เขตวัฒนา กรุงเทพมหานคร"},
	}
	for message, want := range map[string]string{
		"คอนโดที่สาทรยังว่างอยู่มั้ยครับบ": "สาทร สกาย (ตัวอย่าง)",
		"มีห้องว่างที่อโศกมั้ย":            "อโศก การ์เด้น (ตัวอย่าง)",
		"ที่พระราม 3 ว่างไหม":              "ริเวอร์วิว พระราม 3 (ตัวอย่าง)",
		"พระรามที่ 3 มีห้องไหม":            "ริเวอร์วิว พระราม 3 (ตัวอย่าง)",
		"ห้องว่างที่ยานนาวามั้ย":           "", // two projects are in ยานนาวา
		"มีห้องว่างในกรุงเทพไหม":           "", // every project is
		"มีห้องว่างไหมครับ":                "",
		"คอนโดที่สวนหลวง":                  "",
	} {
		if got := ProjectAt(message, rooms); got != want {
			t.Errorf("%q: got %q, want %q", message, got, want)
		}
	}
}
