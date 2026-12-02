package thaitext

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	sizeWord  = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*(?:ตร\.?\s*ม\.?|ตรม\.?|ตารางเมตร|sq\.?\s*m\.?|sqm|m2)`)
	floorWord = regexp.MustCompile(`ชั้น\s*(?:ที่\s*)?([0-9]{1,3})\s*(กว่า|ขึ้นไป)?`)
)

// ParseSize reads a size in square metres, such as "28 ตร.ม.".
func ParseSize(text string) *float64 {
	m := sizeWord.FindStringSubmatch(strings.ToLower(text))
	if m == nil {
		return nil
	}
	size, err := strconv.ParseFloat(m[1], 64)
	if err != nil || size <= 0 || size > 2000 {
		return nil
	}
	return &size
}

// ParseFloor reads "ชั้น 12" as floor 12, "ชั้น 20 กว่าๆ" as 20 to 29, and
// "ชั้น 10 ขึ้นไป" as 10 and up.
func ParseFloor(text string) (low, high *int) {
	m := floorWord.FindStringSubmatch(text)
	if m == nil {
		return nil, nil
	}
	n, _ := strconv.Atoi(m[1])
	switch m[2] {
	case "กว่า":
		top := n + 9
		return &n, &top
	case "ขึ้นไป":
		return &n, nil
	}
	return &n, &n
}
