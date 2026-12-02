package thaitext

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Months as people write them: the stem of the full name ("มกรา" for มกราคม),
// the abbreviation ("ม.ค.") or English. English "may" is left out: it's far
// more often the verb.
var months = []struct{ stem, short, english string }{
	{"มกรา", "ม.ค.", "jan"}, {"กุมภา", "ก.พ.", "feb"}, {"มีนา", "มี.ค.", "mar"}, {"เมษา", "เม.ย.", "apr"},
	{"พฤษภา", "พ.ค.", ""}, {"มิถุนา", "มิ.ย.", "jun"}, {"กรกฎา", "ก.ค.", "jul"}, {"สิงหา", "ส.ค.", "aug"},
	{"กันยา", "ก.ย.", "sep"}, {"ตุลา", "ต.ค.", "oct"}, {"พฤศจิกา", "พ.ย.", "nov"}, {"ธันวา", "ธ.ค.", "dec"},
}

var (
	monthDate = func() *regexp.Regexp {
		var names []string
		for _, m := range months {
			names = append(names, m.stem+`(?:คม|ยน|พันธ์)?`, regexp.QuoteMeta(m.short), regexp.QuoteMeta(strings.TrimSuffix(m.short, ".")))
			if m.english != "" {
				names = append(names, `\b`+m.english+`[a-z]*\b`)
			}
		}
		// [ต้น|กลาง|ปลาย|สิ้น] [เดือน] [วันที่] [day] month [year]
		return regexp.MustCompile(`(ต้น|กลาง|ปลาย|สิ้น)?(?:เดือน)?\s*(?:วันที่\s*)?(\d{1,2})?\s*(` + strings.Join(names, "|") + `)\.?\s*(\d{4}|\d{2}(?:\D|$))?`)
	}()
	relative = regexp.MustCompile(`(ต้น|กลาง|ปลาย|สิ้น)?เดือน(หน้า|นี้)|พรุ่งนี้|มะรืน|(?:อาทิตย์|สัปดาห์|วีค)หน้า|ต้นปีหน้า|next month|tomorrow|next week`)
	dayOnly  = regexp.MustCompile(`วันที่\s*(\d{1,2})(?:\D|$)`)
)

// ParseDate reads a date someone means to move in, as Thai chat writes it:
// "1 ม.ค.", "ต้นเดือนหน้า", "กลางมีนา", "ปลายเดือนนี้", "พรุ่งนี้", "วันที่ 15".
// A month already past this year is next year's. It returns the date and the
// words it read, so they aren't read again as a price or a room.
func ParseDate(text string, today time.Time) (*time.Time, string) {
	text = strings.ToLower(text)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	at := func(t time.Time, words string) (*time.Time, string) { return &t, words }

	if m := monthDate.FindStringSubmatch(text); m != nil {
		month := 0
		for i, mo := range months {
			if strings.HasPrefix(m[3], mo.stem) || strings.TrimSuffix(m[3], ".") == strings.TrimSuffix(mo.short, ".") || (mo.english != "" && strings.HasPrefix(m[3], mo.english)) {
				month = i + 1
			}
		}
		year := today.Year()
		if y := strings.TrimRight(m[4], "abcdefghijklmnopqrstuvwxyzกขฃคฅฆงจฉชซฌญฎฏฐฑฒณดตถทธนบปผฝพฟภมยรลวศษสหฬอฮะาิีึืุูเแโใไๅๆ็่้๊๋์ ,."); y != "" {
			n, _ := strconv.Atoi(y)
			switch {
			case n > 2400: // Buddhist era
				year = n - 543
			case n > 1900:
				year = n
			case n >= 60: // "69" is 2569
				year = n + 2500 - 543
			default:
				year = 2000 + n
			}
		} else if time.Month(month) < today.Month() {
			year++
		}
		day := part(m[1], year, time.Month(month))
		if m[2] != "" {
			day, _ = strconv.Atoi(m[2])
		}
		if day < 1 || day > daysIn(year, time.Month(month)) {
			return nil, ""
		}
		return at(time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC), m[0])
	}

	if m := relative.FindStringSubmatch(text); m != nil {
		switch {
		case strings.Contains(m[0], "พรุ่งนี้") || m[0] == "tomorrow":
			return at(today.AddDate(0, 0, 1), m[0])
		case strings.Contains(m[0], "มะรืน"):
			return at(today.AddDate(0, 0, 2), m[0])
		case strings.HasSuffix(m[0], "หน้า") && !strings.Contains(m[0], "เดือน") && !strings.Contains(m[0], "ปี") || m[0] == "next week":
			return at(today.AddDate(0, 0, 7), m[0])
		case m[0] == "ต้นปีหน้า":
			return at(time.Date(today.Year()+1, 1, 1, 0, 0, 0, 0, time.UTC), m[0])
		}
		first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
		if m[2] == "หน้า" || m[0] == "next month" {
			first = first.AddDate(0, 1, 0)
		}
		day := part(m[1], first.Year(), first.Month())
		if m[1] == "" && m[2] == "นี้" {
			return at(today, m[0]) // "เดือนนี้" is any day from now
		}
		return at(time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, time.UTC), m[0])
	}

	if m := dayOnly.FindStringSubmatch(text); m != nil {
		day, _ := strconv.Atoi(m[1])
		month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
		if day < today.Day() {
			month = month.AddDate(0, 1, 0)
		}
		if day < 1 || day > daysIn(month.Year(), month.Month()) {
			return nil, ""
		}
		return at(time.Date(month.Year(), month.Month(), day, 0, 0, 0, 0, time.UTC), strings.TrimRight(m[0], " "))
	}
	return nil, ""
}

// part is the day that "ต้น", "กลาง" or "ปลาย" of a month means.
func part(word string, year int, month time.Month) int {
	switch word {
	case "กลาง":
		return 15
	case "ปลาย":
		return 25
	case "สิ้น":
		return daysIn(year, month)
	}
	return 1
}

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
