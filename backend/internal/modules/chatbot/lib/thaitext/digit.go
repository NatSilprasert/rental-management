package thaitext

import "strconv"

var thaiDigits = map[string]int{"หนึ่ง": 1, "นึง": 1, "สอง": 2, "สาม": 3, "สี่": 4, "ห้า": 5, "หก": 6, "เจ็ด": 7, "แปด": 8, "เก้า": 9}

// Digit reads "2" or "สอง" as 2, and anything else as 0.
func Digit(s string) int {
	if n, ok := thaiDigits[s]; ok {
		return n
	}
	n, _ := strconv.Atoi(s)
	return n
}
