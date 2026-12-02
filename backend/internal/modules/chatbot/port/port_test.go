package port

import (
	"testing"
	"time"

	"rental-management/backend/internal/modules/chatbot/lib/thaitext"
)

func TestFill(t *testing.T) {
	if got := Fill("สวัสดี {name} จาก {business} ผมชื่อ{bot} {other}", "หอสุขใจ", Contact, "เบน"); got != "สวัสดี คุณลูกค้า จาก หอสุขใจ ผมชื่อเบน {other}" {
		t.Errorf("got %q", got)
	}
}

func TestRoomFigures(t *testing.T) {
	rent, deposit, size := int64(850000), int64(1700000), 28.5
	from := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	r := RoomInfo{Number: "205", Floor: "2", Rent: &rent, Deposit: &deposit, SizeSqm: &size, AvailableFrom: &from}
	for _, quoted := range []string{"ห้อง 205 ค่าเช่า 8,500 บาท มัดจำ 17,000 บาท ขนาด 28.5 ว่าง 1 มกราคม 2570", "ว่างตั้งแต่ 2027-01-01"} {
		if figure, made := thaitext.UnverifiedFigure(quoted, r.Figures()); made {
			t.Errorf("%q: %s is in the facts", quoted, figure)
		}
	}
	if _, made := thaitext.UnverifiedFigure("ค่าเช่า 9,500 บาท", r.Figures()); !made {
		t.Error("a price that isn't in the facts should be caught")
	}
}
