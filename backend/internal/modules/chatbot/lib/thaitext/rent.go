package thaitext

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	minRentBaht = 1000
	maxRentBaht = 10_000_000
	// A rent given without "งบ" or "ไม่เกิน" is the price of a room someone saw,
	// so rooms within this share of it count.
	rentLeeway = 0.10
	// A bare number counts as a rent only from this much, since smaller ones
	// are more likely room numbers or floors.
	minBareRentBaht = 3000
)

var (
	// "8-10k", "8,000 - 10,000", "8 ถึง 10 พัน"
	rentRange = regexp.MustCompile(`([0-9][0-9,]*(?:\.[0-9]+)?)\s*(k|พัน|หมื่น)?\s*(?:-|–|~|ถึง)\s*([0-9][0-9,]*(?:\.[0-9]+)?)\s*(k|พัน|หมื่น)?`)
	// "12,000", "12k", "8 พัน", "1.2 หมื่น"
	rentNumber = regexp.MustCompile(`([0-9][0-9,]*(?:\.[0-9]+)?)\s*(k|พัน|หมื่น|บาท)?`)
	// "หมื่นสอง", "หมื่นนึง", "สองหมื่น", "แปดพัน"
	thaiNumber = `(?:[1-9]|หนึ่ง|นึง|สอง|สาม|สี่|ห้า|หก|เจ็ด|แปด|เก้า)`
	rentWords  = regexp.MustCompile(`(` + thaiNumber + `)?\s*หมื่น\s*(` + thaiNumber + `)?(?:\s*พัน)?|(` + thaiNumber + `)\s*พัน`)

	atMost  = regexp.MustCompile(`(?:งบ|ไม่เกิน|ต่ำกว่า|ถูกกว่า|ไม่ถึง|ไม่แพงกว่า|budget|under|max)\S*\s*(?:ประมาณ|ที่)?\s*$`)
	atLeast = regexp.MustCompile(`(?:ตั้งแต่|ขั้นต่ำ|อย่างน้อย|มากกว่า|min)\s*$`)
	// What comes before a number that isn't a rent.
	notRent = regexp.MustCompile(`(?:ห้อง|room|ชั้น|เลขที่)\s*$`)
)

func unit(amount float64, u string) float64 {
	switch u {
	case "k", "พัน":
		return amount * 1000
	case "หมื่น":
		return amount * 10_000
	}
	return amount
}

func toNumber(s string) float64 {
	n, _ := strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
	return n
}

// amount is a rent in a message and where it starts.
type amount struct {
	baht  float64
	start int
}

// amounts finds the numbers in a message that could be a rent.
func amounts(text string, notRents []string) []amount {
	var out []amount
	for _, m := range rentWords.FindAllStringSubmatchIndex(text, -1) {
		// "1.2 หมื่น": the 2 is part of a number, which rentNumber reads whole.
		if m[0] > 0 && strings.ContainsAny(text[m[0]-1:m[0]], "0123456789.,") {
			continue
		}
		group := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return text[m[2*i]:m[2*i+1]]
		}
		var baht float64
		switch {
		case group(3) != "": // "แปดพัน"
			baht = float64(Digit(group(3))) * 1000
		default: // "หมื่น", with a count before it and thousands after it
			tens := 1
			if group(1) != "" {
				tens = Digit(group(1))
			}
			baht = float64(tens) * 10_000
			// "หมื่นนึง" is ten thousand; "หมื่นสอง" is twelve.
			if after := group(2); after != "" && Digit(after) != 1 {
				baht += float64(Digit(after)) * 1000
			}
		}
		out = append(out, amount{baht, m[0]})
	}
	for _, m := range rentNumber.FindAllStringSubmatchIndex(text, -1) {
		raw, u := text[m[2]:m[3]], ""
		if m[4] >= 0 {
			u = text[m[4]:m[5]]
		}
		if notRent.MatchString(text[:m[0]]) || slices.Contains(notRents, strings.ToUpper(raw)) {
			continue
		}
		// A number of thousands spelled after it ("1.2 หมื่น") is taken by rentWords too; skip those.
		if slices.ContainsFunc(out, func(a amount) bool { return a.start == m[0] }) {
			continue
		}
		baht := unit(toNumber(raw), u)
		bare := u == "" && !strings.Contains(raw, ",")
		if bare && baht < minBareRentBaht {
			continue
		}
		out = append(out, amount{baht, m[0]})
	}
	return slices.DeleteFunc(out, func(a amount) bool { return a.baht < minRentBaht || a.baht > maxRentBaht })
}

// ParseRent reads the rent a message asks about, in satang: a range, a most
// ("งบ 12000"), a least ("ตั้งแต่ 9000"), or a price, which allows a little
// either side.
func ParseRent(text string, notRents []string) (low, high, about *int64) {
	text = strings.ToLower(text)
	satang := func(baht float64) *int64 {
		v := int64(math.Round(baht * 100))
		return &v
	}
	if m := rentRange.FindStringSubmatch(text); m != nil {
		a, b := toNumber(m[1]), toNumber(m[3])
		ua := m[2]
		if ua == "" {
			ua = m[4] // "8-10k": the unit is written once
		}
		a, b = unit(a, ua), unit(b, m[4])
		if a >= minRentBaht && b <= maxRentBaht && a < b {
			return satang(a), satang(b), nil
		}
	}
	found := amounts(text, notRents)
	if len(found) == 0 {
		return nil, nil, nil
	}
	a := found[0]
	before := text[:a.start]
	switch {
	case atMost.MatchString(before):
		return nil, satang(a.baht), nil
	case atLeast.MatchString(before):
		return satang(a.baht), nil, nil
	}
	return satang(a.baht * (1 - rentLeeway)), satang(a.baht * (1 + rentLeeway)), satang(a.baht)
}
