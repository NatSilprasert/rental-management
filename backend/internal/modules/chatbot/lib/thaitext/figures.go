// Package thaitext reads what people write in Thai chat: prices as "หมื่นสอง"
// or "8-10k", floors, sizes, and the figures in a text. It knows nothing of
// rooms.
package thaitext

import (
	"regexp"
	"strings"
)

var number = regexp.MustCompile(`\d[\d,]*(?:\.\d+)?`)

// UnverifiedFigure reports a price, size or other figure in answer that none
// of the sources contain: a number the AI made up. Numbers under 100 (floors,
// counts, hours) are ignored.
func UnverifiedFigure(answer string, sources ...string) (string, bool) {
	known := map[string]bool{}
	for _, t := range sources {
		for _, n := range number.FindAllString(t, -1) {
			known[strings.ReplaceAll(n, ",", "")] = true
		}
	}
	for _, n := range number.FindAllString(answer, -1) {
		plain := strings.ReplaceAll(n, ",", "")
		whole, _, _ := strings.Cut(plain, ".")
		if len(whole) >= 3 && !known[plain] && !known[whole] {
			return n, true
		}
	}
	return "", false
}

// Foreign is whether a message is written in another language than Thai: it
// has words in Latin letters and no Thai at all.
func Foreign(message string) bool {
	letters := 0
	for _, r := range message {
		switch {
		case r >= 0x0E00 && r <= 0x0E7F:
			return false
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z':
			letters++
		}
	}
	return letters >= 4
}
