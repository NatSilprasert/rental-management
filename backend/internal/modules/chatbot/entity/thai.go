package entity

import (
	"fmt"
	"time"
)

// The bot speaks Thai, so what it says about rooms is worded here: room types,
// statuses and facilities as the web app's Thai text calls them.

// RoomTypes are the types a message can ask for, in the order they're offered.
var RoomTypes = []string{"studio", "one_bedroom", "two_bedroom", "three_bedroom", "duplex", "penthouse"}

var RoomTypeThai = map[string]string{
	"studio": "สตูดิโอ", "one_bedroom": "1 ห้องนอน", "two_bedroom": "2 ห้องนอน",
	"three_bedroom": "3 ห้องนอน", "duplex": "ดูเพล็กซ์", "penthouse": "เพนต์เฮาส์",
}

var StatusThai = map[string]string{
	"available": "ว่าง", "reserved": "จองแล้ว", "occupied": "มีผู้เช่า", "maintenance": "ซ่อมแซม", "unlisted": "ไม่เปิดให้เช่า",
}

var FacilityThai = map[string]string{
	"security_24h": "รปภ. 24 ชม.", "cctv": "กล้องวงจรปิด", "keycard": "ระบบคีย์การ์ด", "parking": "ที่จอดรถ",
	"ev_charger": "ที่ชาร์จรถไฟฟ้า", "pool": "สระว่ายน้ำ", "kids_pool": "สระเด็ก", "jacuzzi": "จากุซซี่",
	"sauna": "ซาวน่า", "steam_room": "ห้องอบไอน้ำ", "fitness": "ฟิตเนส", "garden": "สวน",
	"playground": "สนามเด็กเล่น", "jogging_track": "ลู่วิ่ง", "rooftop": "รูฟท็อป / สกายเลานจ์",
	"coworking": "โคเวิร์กกิงสเปซ", "library": "ห้องสมุด", "meeting_room": "ห้องประชุม", "laundry": "ห้องซักรีด",
	"convenience_store": "ร้านสะดวกซื้อ", "restaurant": "ร้านอาหาร", "shuttle": "รถรับส่ง", "bbq": "พื้นที่ปิ้งย่าง",
	"pet_area": "พื้นที่สัตว์เลี้ยง",
}

var AmenityThai = map[string]string{
	"fully_furnished": "เฟอร์นิเจอร์ครบ", "air_conditioner": "แอร์", "water_heater": "เครื่องทำน้ำอุ่น",
	"refrigerator": "ตู้เย็น", "microwave": "ไมโครเวฟ", "stove": "เตาไฟฟ้า", "washing_machine": "เครื่องซักผ้า",
	"tv": "ทีวี", "internet": "อินเทอร์เน็ต", "bed": "เตียง", "wardrobe": "ตู้เสื้อผ้า", "sofa": "โซฟา",
	"desk": "โต๊ะทำงาน", "dining_table": "โต๊ะกินข้าว", "bathtub": "อ่างอาบน้ำ", "digital_lock": "ประตูดิจิทัลล็อก",
}

// Thai returns the text for a code, or the code itself when it has none.
func Thai(labels map[string]string, code string) string {
	if t, ok := labels[code]; ok {
		return t
	}
	return code
}

var thaiMonths = [...]string{"มกราคม", "กุมภาพันธ์", "มีนาคม", "เมษายน", "พฤษภาคม", "มิถุนายน", "กรกฎาคม", "สิงหาคม", "กันยายน", "ตุลาคม", "พฤศจิกายน", "ธันวาคม"}

// ThaiDate writes a day as Thai people do, with the Buddhist year: "1 มกราคม 2570".
func ThaiDate(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), thaiMonths[t.Month()-1], t.Year()+543)
}
