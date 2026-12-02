package thaitext

import "testing"

func ptr[T any](v T) *T { return &v }

func baht(b int64) *int64 { return ptr(b * 100) }

func TestParseRent(t *testing.T) {
	eq := func(a, b *int64) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
	for text, w := range map[string]struct{ low, high, about *int64 }{
		"ไอดีโอ 1 นอน 12,000 ยังว่างมั้ยคะ": {baht(10800), baht(13200), baht(12000)},
		"หมื่นสองยังว่างไหม":                {baht(10800), baht(13200), baht(12000)},
		"ห้องสองหมื่น":                      {baht(18000), baht(22000), baht(20000)},
		"งบ 9000":                           {nil, baht(9000), nil},
		"ไม่เกิน 9 พัน":                     {nil, baht(9000), nil},
		"งบหมื่นนึง":                        {nil, baht(10000), nil},
		"ห้อง 8-10k":                        {baht(8000), baht(10000), nil},
		"8,000 - 12,000 บาท":                {baht(8000), baht(12000), nil},
		"ตั้งแต่ 15000":                     {baht(15000), nil, nil},
		"ราคา 1.2 หมื่น":                    {baht(10800), baht(13200), baht(12000)},
		"มีห้องว่างไหม":                     {},
		"ห้อง 12 ตร.ม. ชั้น 3":              {}, // small numbers aren't rents
		"ห้อง 301 ว่างไหม":                  {}, // a room number isn't a rent
	} {
		low, high, about := ParseRent(text, nil)
		if !eq(low, w.low) || !eq(high, w.high) || !eq(about, w.about) {
			t.Errorf("%q: got %v %v %v", text, deref(low), deref(high), deref(about))
		}
	}
	// A number the caller says isn't a rent is skipped.
	if low, high, about := ParseRent("1201 ยังอยู่ไหม", []string{"1201"}); low != nil || high != nil || about != nil {
		t.Errorf("a room number: %v %v %v", low, high, about)
	}
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func TestParseFloorAndSize(t *testing.T) {
	for text, w := range map[string][2]*int{
		"ชั้น 12": {ptr(12), ptr(12)}, "ชั้น 20 กว่าๆ": {ptr(20), ptr(29)}, "ชั้น 10 ขึ้นไป": {ptr(10), nil}, "ห้องว่างไหม": {},
	} {
		low, high := ParseFloor(text)
		if (low == nil) != (w[0] == nil) || (high == nil) != (w[1] == nil) || (low != nil && *low != *w[0]) || (high != nil && *high != *w[1]) {
			t.Errorf("%q: %v-%v", text, deref(low), deref(high))
		}
	}
	for text, want := range map[string]float64{"28 ตร.ม.": 28, "ideo 30 sqm": 30, "ขนาด 42.5 ตารางเมตร": 42.5, "35ตรม": 35} {
		if got := ParseSize(text); got == nil || *got != want {
			t.Errorf("%q: %v", text, deref(got))
		}
	}
	for _, text := range []string{"ห้อง 12", "0 ตร.ม.", "5000 ตร.ม."} {
		if got := ParseSize(text); got != nil {
			t.Errorf("%q should have no size: %v", text, *got)
		}
	}
	if Digit("สอง") != 2 || Digit("3") != 3 || Digit("x") != 0 {
		t.Error("digits")
	}
}

func TestUnverifiedFigure(t *testing.T) {
	sources := []string{"ค่าไฟหน่วยละ 8 บาท ห้อง 205 ค่าเช่า 8500 ว่างตั้งแต่ 1 มกราคม 2570", "ห้องชั้น 12 ขนาด 28.5 ตร.ม."}
	for answer, made := range map[string]bool{
		"ห้อง 205 ค่าเช่า 8,500 บาทค่ะ": false, // separators don't matter
		"ว่างตั้งแต่ 1 มกราคม 2570 ค่ะ": false,
		"ห้อง 205 ค่าเช่า 7,900 บาทค่ะ": true,
		"อยู่ชั้น 12 ขนาด 28.5 ตร.ม.":   false, // small numbers aren't checked
		"มีเครื่องซักผ้า":               false,
		"ค่าส่วนกลาง 1,200 บาท":         true,
		"ค่าเช่า 8,500.50 บาท":          false, // the whole baht is what's checked
		"โทร 0812345678": true,
	} {
		figure, got := UnverifiedFigure(answer, sources...)
		if got != made {
			t.Errorf("%q: made up %v (%q), want %v", answer, got, figure, made)
		}
	}
	// A figure the tenant mentioned is theirs to hear back.
	if _, made := UnverifiedFigure("งบ 9,000 บาทใช่ไหมคะ", "งบ 9000"); made {
		t.Error("a figure from the question is fine")
	}
}
