package roomsearch

import (
	"fmt"
	"strings"
	"time"

	"rental-management/backend/internal/modules/chatbot/entity"
)

// Voice is how the bot words its answers: the same facts, said by a friendly
// or a professional character, in the speech of a woman (ค่ะ) or a man (ครับ),
// or in English to someone who wrote in another language.
type Voice struct {
	Friendly bool
	Female   bool
	English  bool
}

// VoiceOf is how a character speaks to someone writing in lang ("th", "en").
func VoiceOf(p entity.Persona, lang string) Voice {
	return Voice{Friendly: p.Friendly, Female: p.Female, English: lang != "" && lang != "th"}
}

// A phrase is worded once for each tone in Thai, and once in English. In it, {p} is the particle ending a
// statement (ค่ะ, ครับ), {n} the softened one (นะคะ, นะครับ) and {q} the one
// ending a question (คะ, ครับ). The %s and %d are filled in by say.
type phrase struct{ professional, friendly, english string }

var (
	phNoFree          = phrase{"ตอนนี้ยังไม่มีห้องว่าง{p}", "ตอนนี้ห้องเต็มหมดเลย{p}", "No rooms are free right now."}
	phNoFreeIn        = phrase{"ตอนนี้ %s ยังไม่มีห้องว่าง{p}", "ตอนนี้ %s ห้องเต็มหมดเลย{p}", "No rooms are free at %s right now."}
	phFreesUp         = phrase{"ห้องที่จะว่างเร็วที่สุดคือห้อง %s วันที่ %s {p}", "ห้องที่จะว่างเร็วสุดคือห้อง %s วันที่ %s {n}", "The first to free up is room %s, on %s."}
	phWhichProperty   = phrase{"สอบถามโครงการไหน{q}", "สนใจโครงการไหนดี{q}", "Which property are you interested in?"}
	phAvailable       = phrase{"ยังว่างอยู่{p}", "ยังว่างอยู่เลย{p} ✨", "is available."}
	phAvailableFrom   = phrase{"ว่างตั้งแต่วันที่ %s {p}", "จะว่างตั้งแต่วันที่ %s {n}", "is available from %s."}
	phReserved        = phrase{"ถูกจองแล้ว{p}", "มีคนจองไปแล้ว{n}", "has been reserved."}
	phOccupied        = phrase{"มีผู้เช่าอยู่{p}", "มีผู้เช่าอยู่แล้ว{n}", "is rented out."}
	phOccupiedUntil   = phrase{"มีผู้เช่าอยู่ จะว่างวันที่ %s {p}", "ตอนนี้มีผู้เช่าอยู่ แต่จะว่างวันที่ %s {n}", "is rented out until %s."}
	phMaintenance     = phrase{"อยู่ระหว่างซ่อมแซม{p}", "กำลังซ่อมแซมอยู่{n}", "is under maintenance."}
	phUnlisted        = phrase{"ไม่เปิดให้เช่า{p}", "ไม่เปิดให้เช่า{n}", "is not for rent."}
	phNoneFree        = phrase{"%s ไม่มีห้องว่างแล้ว{p}", "%s ไม่มีห้องว่างแล้ว{n}", "No %s is free any more."}
	phFew             = phrase{"%s มี %d ห้อง ว่าง %d ห้อง{p}", "%s มี %d ห้อง ว่างอยู่ %d ห้อง{n}", "%s: %d rooms, %d free."}
	phMany            = phrase{"%s ยังมีห้องว่าง %d ห้อง{p}", "%s ยังมีห้องว่างอยู่ %d ห้อง{n}", "%s: %d rooms free."}
	phManyCapped      = phrase{"%s ยังมีห้องว่าง %d ห้อง แสดง %d ห้องที่ราคาถูกที่สุด{p}", "%s ยังมีห้องว่างอยู่ %d ห้อง แสดง %d ห้องที่ราคาถูกที่สุดให้{n}", "%s: %d rooms free. Here are the %d cheapest."}
	phInProperties    = phrase{"ห้อง %s มี %d โครงการ{p}", "ห้อง %s มีอยู่ %d โครงการ{n}", "Room %s is in %d properties."}
	phNotFound        = phrase{"ไม่พบห้อง %s%s {p} เดี๋ยวเจ้าหน้าที่ตรวจสอบให้{n}", "ไม่พบห้อง %s%s เลย{p} เดี๋ยวให้เจ้าหน้าที่เช็กให้{n}", "We couldn't find room %s%s. Our staff will check for you."}
	phPropertyHasFree = phrase{"ตอนนี้ %s มีห้องว่างดังนี้{p}", "ตอนนี้ %s มีห้องว่างให้เลือกดังนี้{p}", "These rooms are free at %s:"}
	phNearest         = phrase{"ไม่พบห้องที่ตรงทุกข้อ{p} ที่ใกล้เคียงที่สุด:", "ไม่มีห้องที่ตรงทุกข้อเลย{p} แต่ที่ใกล้เคียงที่สุดคือ:", "Nothing fits everything you asked for. The nearest:"}
	phOtherFree       = phrase{"ตอนนี้มีห้องว่างแบบอื่นดังนี้{p}", "ตอนนี้มีห้องว่างแบบอื่นให้ดูดังนี้{p}", "Other free rooms:"}
	phOtherFreeIn     = phrase{"ตอนนี้ %s มีห้องว่างแบบอื่นดังนี้{p}", "ตอนนี้ %s มีห้องว่างแบบอื่นให้ดูดังนี้{p}", "Other free rooms at %s:"}
	phStatusOther     = phrase{"%s{p}", "%s{n}", "%s."}
	phLocation        = phrase{"%s อยู่ที่ %s {p}", "%s อยู่ที่ %s {n}", "%s is at %s."}
	phLocationPin     = phrase{"ส่งแผนที่ %s ให้{p}", "ส่งแผนที่ %s ให้เลย{n}", "Here's the map to %s."}
	phNoLocation      = phrase{"ขออภัย{p} ยังไม่มีที่ตั้งของ %s ในระบบ เดี๋ยวให้เจ้าหน้าที่ส่งให้{n}", "ขอโทษ{n} ยังไม่มีที่ตั้งของ %s ในระบบ เดี๋ยวให้เจ้าหน้าที่ส่งให้{n}", "Sorry, we don't have the location of %s yet. Our staff will send it to you."}
	phPhotos          = phrase{"รูปห้อง %s ทั้งหมด %d รูป{p}", "รูปห้อง %s มีทั้งหมด %d รูป{n}", "Here are the %[2]d photos of room %[1]s."}
	phNoPhotos        = phrase{"ขออภัย{p} ห้อง %s ยังไม่มีรูปเพิ่มเติมในระบบ เดี๋ยวให้เจ้าหน้าที่ส่งให้{n}", "ขอโทษ{n} ห้อง %s ยังไม่มีรูปเพิ่มในระบบ เดี๋ยวให้เจ้าหน้าที่ส่งให้{n}", "Sorry, room %s has no photos yet. Our staff will send some."}
	phOthersNear      = phrase{"โครงการใกล้เคียงที่ยังมีห้องว่างดังนี้{p}", "โครงการแถวใกล้เคียงที่ยังมีห้องว่างให้ดูดังนี้{p}", "Properties nearby with free rooms:"}
	phOthersAny       = phrase{"โครงการอื่นที่ยังมีห้องว่างดังนี้{p}", "โครงการอื่นที่ยังมีห้องว่างให้ดูดังนี้{p}", "Other properties with free rooms:"}
	phOthersNone      = phrase{"ขออภัย{p} ตอนนี้โครงการอื่นยังไม่มีห้องว่าง", "ขอโทษ{n} ตอนนี้โครงการอื่นเต็มหมดเลย{p}", "Sorry, there are no free rooms at our other properties right now."}
	phClose           = phrase{"สนใจนัดเข้าชมห้องไหม{q}", "สนใจนัดชมห้องไหม{q}", "Would you like to book a viewing?"}
	phCloseTaken      = phrase{"สนใจให้แนะนำห้องอื่นที่ว่างแทนไหม{q}", "อยากให้หาห้องอื่นที่ว่างแทนไหม{q}", "Would you like me to find another free room?"}
)

// say words a phrase in this voice, filling in its arguments.
func (v Voice) say(ph phrase, args ...any) string {
	text, particle, soft, question := ph.professional, "ค่ะ", "นะคะ", "คะ"
	switch {
	case v.English:
		text = ph.english
	case v.Friendly:
		text = ph.friendly
	}
	if !v.Female {
		particle, soft, question = "ครับ", "นะครับ", "ครับ"
	}
	text = strings.NewReplacer("{p}", particle, "{n}", soft, "{q}", question).Replace(text)
	if len(args) == 0 {
		return text
	}
	return fmt.Sprintf(text, args...)
}

// kind names a room type: "สตูดิโอ", "Studio".
func (v Voice) kind(code string) string {
	if v.English {
		return englishKinds[code]
	}
	return entity.Thai(entity.RoomTypeThai, code)
}

var englishKinds = map[string]string{
	"studio": "Studio", "one_bedroom": "1 bedroom", "two_bedroom": "2 bedrooms",
	"three_bedroom": "3 bedrooms", "duplex": "Duplex", "penthouse": "Penthouse",
}

// date writes a day: "1 มกราคม 2570", "1 Jan 2027".
func (v Voice) date(t time.Time) string {
	if v.English {
		return t.Format("2 Jan 2006")
	}
	return entity.ThaiDate(t)
}

// baht writes a rent: "12,000 บาท", "12,000 THB".
func (v Voice) baht(satang int64) string {
	if v.English {
		return formatBaht(satang) + " THB"
	}
	return formatBaht(satang) + " บาท"
}

// room names a room: "ห้อง A202", "Room A202".
func (v Voice) room(number string) string {
	if v.English {
		return "Room " + number
	}
	return "ห้อง " + number
}

// pick is the Thai or the English of something not worth a phrase.
func (v Voice) pick(thai, english string) string {
	if v.English {
		return english
	}
	return thai
}
