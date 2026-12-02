package thaitext

import "testing"

func TestUnverifiedFigure(t *testing.T) {
	for answer, want := range map[string]bool{
		"ค่าเช่า 12,000 บาทค่ะ":         false, // in the facts
		"ค่าเช่า 12000 บาทค่ะ":          false, // written without a comma
		"มัดจำ 24,000 บาทค่ะ":           true,  // made up
		"ชั้น 12 ห้อง 2 ห้องนอนค่ะ":     false, // small numbers are ignored
		"ขนาด 35.5 ตร.ม.":               false,
		"The rent is 12,000 THB.":       false,
		"ค่าไฟหน่วยละ 8 บาท ค่าน้ำ 150": true,
	} {
		if _, made := UnverifiedFigure(answer, "ห้อง A202 ค่าเช่า 12,000 ขนาด 35.5", "ค่าไฟหน่วยละ 8 บาท"); made != want {
			t.Errorf("%q: got %v", answer, made)
		}
	}
}
