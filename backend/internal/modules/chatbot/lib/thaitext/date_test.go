package thaitext

import (
	"testing"
	"time"
)

func TestParseDate(t *testing.T) {
	today := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	for text, want := range map[string]string{
		"จะเข้าอยู่ 1 ม.ค. มีห้องไหม": "2027-01-01",
		"เข้าอยู่ ม.ค. 70":            "2027-01-01",
		"15 มกราคม 2570":              "2027-01-15",
		"กลางมีนา":                    "2027-03-15",
		"ต้นเดือนหน้าว่างไหม":         "2027-01-01",
		"ปลายเดือนนี้":                "2026-12-25",
		"สิ้นเดือนหน้า":               "2027-01-31",
		"พรุ่งนี้เข้าได้ไหม":          "2026-12-03",
		"อาทิตย์หน้า":                 "2026-12-09",
		"วันที่ 20 เข้าได้ไหม":        "2026-12-20",
		"วันที่ 1":                    "2027-01-01",
		"move in jan":                 "2027-01-01",
		"ธันวานี้":                    "2026-12-01",
		"งบ 12,000 มีห้องไหม":         "",
		"ห้อง 1204 ว่างไหม":           "",
	} {
		got, _ := ParseDate(text, today)
		s := ""
		if got != nil {
			s = got.Format(time.DateOnly)
		}
		if s != want {
			t.Errorf("%q: got %q, want %q", text, s, want)
		}
	}
}

func TestForeign(t *testing.T) {
	for text, want := range map[string]bool{"is room 205 available?": true, "A202 ว่างไหม": false, "a202": false, "สวัสดี": false} {
		if Foreign(text) != want {
			t.Errorf("%q", text)
		}
	}
}
