package roomsearch

import (
	"fmt"
	"strings"

	"rental-management/backend/internal/modules/chatbot/entity"
)

// Voice is how the bot words its answers: the same facts, said by a friendly
// or a professional character, in the speech of a woman (ค่ะ) or a man (ครับ).
type Voice struct {
	Friendly bool
	Female   bool
}

// VoiceOf is how a character speaks.
func VoiceOf(p entity.Persona) Voice { return Voice{Friendly: p.Friendly, Female: p.Female} }

// A phrase is worded once for each tone. In it, {p} is the particle ending a
// statement (ค่ะ, ครับ), {n} the softened one (นะคะ, นะครับ) and {q} the one
// ending a question (คะ, ครับ). The %s and %d are filled in by say.
type phrase struct{ professional, friendly string }

var (
	phNoFree         = phrase{"ตอนนี้ยังไม่มีห้องว่าง{p}", "ตอนนี้ห้องเต็มหมดเลย{p}"}
	phNoFreeIn       = phrase{"ตอนนี้ %s ยังไม่มีห้องว่าง{p}", "ตอนนี้ %s ห้องเต็มหมดเลย{p}"}
	phFreesUp        = phrase{"ห้องที่จะว่างเร็วที่สุดคือห้อง %s วันที่ %s {p}", "ห้องที่จะว่างเร็วสุดคือห้อง %s วันที่ %s {n}"}
	phWhichProject   = phrase{"สอบถามโครงการไหน{q}", "สนใจโครงการไหนดี{q}"}
	phAvailable      = phrase{"ยังว่างอยู่{p}", "ยังว่างอยู่เลย{p} ✨"}
	phAvailableFrom  = phrase{"ว่างตั้งแต่วันที่ %s {p}", "จะว่างตั้งแต่วันที่ %s {n}"}
	phReserved       = phrase{"ถูกจองแล้ว{p}", "มีคนจองไปแล้ว{n}"}
	phOccupied       = phrase{"มีผู้เช่าอยู่{p}", "มีผู้เช่าอยู่แล้ว{n}"}
	phOccupiedUntil  = phrase{"มีผู้เช่าอยู่ จะว่างวันที่ %s {p}", "ตอนนี้มีผู้เช่าอยู่ แต่จะว่างวันที่ %s {n}"}
	phMaintenance    = phrase{"อยู่ระหว่างซ่อมแซม{p}", "กำลังซ่อมแซมอยู่{n}"}
	phUnlisted       = phrase{"ไม่เปิดให้เช่า{p}", "ไม่เปิดให้เช่า{n}"}
	phNoneFree       = phrase{"%s ไม่มีห้องว่างแล้ว{p}", "%s ไม่มีห้องว่างแล้ว{n}"}
	phFew            = phrase{"%s มี %d ห้อง ว่าง %d ห้อง{p}", "%s มี %d ห้อง ว่างอยู่ %d ห้อง{n}"}
	phMany           = phrase{"%s ยังมีห้องว่าง %d ห้อง{p}", "%s ยังมีห้องว่างอยู่ %d ห้อง{n}"}
	phManyCapped     = phrase{"%s ยังมีห้องว่าง %d ห้อง แสดง %d ห้องที่ราคาถูกที่สุด{p}", "%s ยังมีห้องว่างอยู่ %d ห้อง แสดง %d ห้องที่ราคาถูกที่สุดให้{n}"}
	phInProjects     = phrase{"ห้อง %s มี %d โครงการ{p}", "ห้อง %s มีอยู่ %d โครงการ{n}"}
	phNotFound       = phrase{"ไม่พบห้อง %s%s {p} เดี๋ยวเจ้าหน้าที่ตรวจสอบให้{n}", "ไม่พบห้อง %s%s เลย{p} เดี๋ยวให้เจ้าหน้าที่เช็กให้{n}"}
	phProjectHasFree = phrase{"ตอนนี้ %s มีห้องว่างดังนี้{p}", "ตอนนี้ %s มีห้องว่างให้เลือกดังนี้{p}"}
	phNearest        = phrase{"ไม่พบห้องที่ตรงทุกข้อ{p} ที่ใกล้เคียงที่สุด:", "ไม่มีห้องที่ตรงทุกข้อเลย{p} แต่ที่ใกล้เคียงที่สุดคือ:"}
	phOtherFree      = phrase{"ตอนนี้มีห้องว่างแบบอื่นดังนี้{p}", "ตอนนี้มีห้องว่างแบบอื่นให้ดูดังนี้{p}"}
	phOtherFreeIn    = phrase{"ตอนนี้ %s มีห้องว่างแบบอื่นดังนี้{p}", "ตอนนี้ %s มีห้องว่างแบบอื่นให้ดูดังนี้{p}"}
	phStatusOther    = phrase{"%s{p}", "%s{n}"}
	phLocation       = phrase{"%s อยู่ที่ %s {p}", "%s อยู่ที่ %s {n}"}
	phLocationPin    = phrase{"ส่งแผนที่ %s ให้{p}", "ส่งแผนที่ %s ให้เลย{n}"}
	phNoLocation     = phrase{"ขออภัย{p} ยังไม่มีที่ตั้งของ %s ในระบบ เดี๋ยวให้เจ้าหน้าที่ส่งให้{n}", "ขอโทษ{n} ยังไม่มีที่ตั้งของ %s ในระบบ เดี๋ยวให้เจ้าหน้าที่ส่งให้{n}"}
	phPhotos         = phrase{"รูปห้อง %s ทั้งหมด %d รูป{p}", "รูปห้อง %s มีทั้งหมด %d รูป{n}"}
	phNoPhotos       = phrase{"ขออภัย{p} ห้อง %s ยังไม่มีรูปเพิ่มเติมในระบบ เดี๋ยวให้เจ้าหน้าที่ส่งให้{n}", "ขอโทษ{n} ห้อง %s ยังไม่มีรูปเพิ่มในระบบ เดี๋ยวให้เจ้าหน้าที่ส่งให้{n}"}
	phClose          = phrase{"สนใจนัดเข้าชมห้องไหม{q}", "สนใจนัดชมห้องไหม{q}"}
	phCloseTaken     = phrase{"สนใจให้แนะนำห้องอื่นที่ว่างแทนไหม{q}", "อยากให้หาห้องอื่นที่ว่างแทนไหม{q}"}
)

// say words a phrase in this voice, filling in its arguments.
func (v Voice) say(ph phrase, args ...any) string {
	text, particle, soft, question := ph.professional, "ค่ะ", "นะคะ", "คะ"
	if v.Friendly {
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
