// Package understander implements port.Understander with the AI clients in
// platform/ai: it words the questions about a tenant's message for each model.
package understander

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
)

// What the AI is asked, in Thai. The same questions go to either AI.
const (
	askCustom  = "custom"
	askRoute   = "route"
	askProject = "project"
	askAlso    = "also"

	noCustom  = "none"
	noProject = "none"
)

type option struct{ Key, Description string }

// question is one multiple choice. Options end with the one that means "none of these".
type question struct {
	Name         string
	Instructions string
	Options      []option
}

var routeOptions = []option{
	{string(port.RouteGreeting), "ทักทายเพื่อเริ่มคุย หรือรับทราบ โดยยังไม่มีคำถาม และไม่ได้ตอบคำถามที่บอทเพิ่งถาม ตัวอย่าง: สวัสดีครับ | หวัดดีค่ะ | hello"},
	{string(port.RouteGoodbye), "จบบทสนทนา ขอบคุณ ปฏิเสธข้อเสนอ หรือบอกลา โดยไม่มีคำถามต่อ " +
		"ตัวอย่าง: ขอบคุณครับ | ไม่เป็นไรค่ะ ขอบคุณ | โอเค ขอบคุณมาก | แค่นี้ก่อนครับ | ไว้ก่อนนะคะ | เดี๋ยวลองคิดดูก่อน | บาย | thank you"},
	{string(port.RouteNegotiate), "ต่อราคา ขอส่วนลด เสนอราคาที่ต่ำกว่า หรือขอโปรโมชั่น " +
		"ตัวอย่าง: ลดได้ไหม | 35,000 ได้มั้ย | ขอราคาพิเศษหน่อย | ต่อได้อีกไหม | ถ้าเช่า 2 ปีลดให้ได้ไหม | ฟรีค่าส่วนกลางได้ไหม"},
	{string(port.RouteAskPerson), "ขอคุยกับคน เจ้าหน้าที่ แอดมิน หรือเจ้าของ ขอเบอร์โทร หรือให้โทรกลับ " +
		"ตัวอย่าง: ขอคุยกับแอดมิน | ขอคุยกับคนจริง | โทรได้ไหม | ขอเบอร์เจ้าของ | ให้เจ้าหน้าที่โทรกลับหน่อย"},
	{string(port.RouteLocation), "ถามที่ตั้งของโครงการ ขอแผนที่ ขอโลเคชัน หรือถามว่าอยู่ตรงไหน " +
		"ตัวอย่าง: อยู่ตรงไหน | ขอโลเคชันหน่อย | ขอพิกัด | ส่งแผนที่ให้หน่อย | ไปยังไง | where is it"},
	{string(port.RoutePhotos), "ขอรูปห้องเพิ่ม ขอดูรูปทั้งหมด หรือขอรูปส่วนใดส่วนหนึ่งของห้อง " +
		"ตัวอย่าง: ขอรูปเพิ่มหน่อย | มีรูปอีกไหม | ขอรูปห้องน้ำ | ส่งรูปห้อง 301 ให้ดูหน่อย | ขอดูรูปห้องนั้น"},
	{string(port.RouteRoomSearch), "ถามว่าห้องหรือโครงการยังว่างไหม อยากหาห้อง อยากดูห้อง หรือขอดูรายละเอียดห้องโดยรวม (ภาพรวม รูป ข้อมูลห้องทั้งหมด) ที่ต้องการให้ส่งการ์ดห้องไปให้ดู " +
		"ตัวอย่าง: ห้องนี้ยังว่างไหมคะ | ไอดีโอ 1 นอน 12,000 ยังอยู่ไหม | สตูดิโอที่สาทร ชั้น 20 กว่าๆ ยังว่างไหม | A202 ว่างไหม | " +
		"มีห้องว่างไหม | งบ 8000 มีห้องอะไรบ้าง | ขอดูรายละเอียดห้อง 301 หน่อย | ขอดูห้องหน่อย | จะเข้าอยู่ต้นเดือนหน้ามีห้องไหม | ที่อโศกมีอะไรบ้าง | แถวสุขุมวิทมีห้องไหม"},
	{string(port.RouteRentalQuestion), "คำถามเจาะจงเรื่องเดียว เช่น ราคาหรือค่าเช่า เงินมัดจำ ขนาด ชั้น ค่าใช้จ่าย สัญญา กฎ สิ่งอำนวยความสะดวก ซึ่งตอบเป็นข้อความสั้นๆ ได้ ไม่ต้องส่งการ์ดห้อง " +
		"รวมถึงข้อความต่อเนื่องจากบทสนทนา เช่น ตอบรับหรือปฏิเสธที่บอทชวนนัดชมห้อง บอกวันเวลาที่สะดวก ถามต่อจากห้องที่คุยกัน (ได้เลย | สนใจครับ | เสาร์นี้ได้ไหม | แล้วมัดจำล่ะ) " +
		"ตัวอย่าง: ค่าเช่าเท่าไหร่ | ราคาเท่าไหร่ | ห้อง 301 ราคาเท่าไหร่ | ค่าไฟเท่าไหร่ | ห้อง 301 มีเครื่องซักผ้าไหม | มัดจำกี่เดือน | สัญญาขั้นต่ำกี่เดือน | เช่า 3 เดือนได้ไหม | มีรายวันไหม | รับ co-agent ไหม | ค่าคอมกี่ % | ใกล้ BTS ไหม | เลี้ยงสัตว์ได้ไหม | มีสระว่ายน้ำไหม"},
	{string(port.RouteOffTopic), "ไม่เกี่ยวกับการเช่าห้อง"},
}

func projectKey(i int) string { return "p" + strconv.Itoa(i+1) }

// projectsOf lists the projects the rooms belong to, in the order they appear.
func projectsOf(rooms []port.RoomInfo) []string {
	var out []string
	for _, r := range rooms {
		if !slices.Contains(out, r.ProjectName) {
			out = append(out, r.ProjectName)
		}
	}
	return out
}

// describeProject is a project as the AI is shown it, with the words a tenant
// may use for it: where it is and what kinds of room it has.
func describeProject(name string, rooms []port.RoomInfo) string {
	var free int
	var low, high int64
	var address string
	var kinds []string
	for _, r := range rooms {
		if r.ProjectName != name {
			continue
		}
		address = cmp.Or(address, r.Address)
		if r.Available() {
			free++
		}
		if kind := entity.Thai(entity.RoomTypeThai, r.Type); !slices.Contains(kinds, kind) {
			kinds = append(kinds, kind)
		}
		if r.Rent != nil && (low == 0 || *r.Rent < low) {
			low = *r.Rent
		}
		if r.Rent != nil && *r.Rent > high {
			high = *r.Rent
		}
	}
	parts := []string{name}
	if address != "" {
		parts = append(parts, address)
	}
	parts = append(parts, "มี "+strings.Join(kinds, ", "), fmt.Sprintf("ห้องว่าง %d ห้อง", free))
	if high > 0 {
		parts = append(parts, fmt.Sprintf("ค่าเช่า %d-%d บาท", low/100, high/100))
	}
	return strings.Join(parts, " | ")
}

// questionsFor lists what to ask about a message. A question with nothing to
// choose from is left out.
func questionsFor(in port.UnderstandInput) []question {
	var qs []question
	if len(in.Customs) > 0 {
		q := question{Name: askCustom, Instructions: "ข้อความนี้ตรงกับเรื่องไหนที่เจ้าของตั้งคำตอบไว้"}
		for _, c := range in.Customs {
			q.Options = append(q.Options, option{c.Key, c.Criteria()})
		}
		qs = append(qs, question{q.Name, q.Instructions, append(q.Options, option{noCustom, "ไม่ตรงกับเรื่องข้างบน"})})
	}
	qs = append(qs, question{askRoute, "ข้อความนี้เป็นเรื่องประเภทไหน", routeOptions})
	qs = append(qs, question{askAlso, "นอกจากถามว่าห้องว่างไหมหรือขอดูห้อง ข้อความนี้ถามเรื่องเจาะจงอื่นด้วยไหม (ค่าใช้จ่าย สัญญา กฎ สิ่งอำนวยความสะดวก การเดินทาง สัตว์เลี้ยง)", []option{
		{"yes", "ถามเรื่องอื่นด้วย ตัวอย่าง: 3001 ว่างไหม ค่าไฟเท่าไหร่ | มีห้องว่างไหม เลี้ยงแมวได้ไหม | สตูดิโอยังอยู่ไหม มีที่จอดรถไหม"},
		{"no", "ถามเรื่องเดียว หรือไม่ได้ถามว่าห้องว่าง"},
	}})
	if projects := projectsOf(in.Rooms); len(projects) > 0 {
		q := question{Name: askProject, Instructions: "ข้อความนี้พูดถึงโครงการไหน (ชื่ออาจพิมพ์ย่อ พิมพ์ไม่ครบ หรือสะกดเป็นภาษาไทย เช่น ไอดีโอ คือ Ideo) " +
			"ถ้าพูดถึงย่าน ถนน หรือเขตที่ตรงกับที่อยู่ของโครงการเดียว เช่น คอนโดที่สาทร ให้เลือกโครงการนั้น"}
		for i, name := range projects {
			q.Options = append(q.Options, option{projectKey(i), describeProject(name, in.Rooms)})
		}
		qs = append(qs, question{q.Name, q.Instructions, append(q.Options, option{noProject, "ไม่ได้ระบุโครงการ หรือย่านที่พูดถึงไม่ตรงกับโครงการใด หรือตรงกับหลายโครงการ"})})
	}
	return qs
}

type choice struct {
	Key        string
	Confidence float64
}

// assemble turns the answers, by question, into an Understanding. A missing
// answer or "none of these" leaves a Pick empty.
func assemble(in port.UnderstandInput, answers map[string]choice) port.Understanding {
	var u port.Understanding
	if c, ok := answers[askCustom]; ok && c.Key != noCustom {
		u.Custom = port.Pick{Value: c.Key, Confidence: c.Confidence}
	}
	if c, ok := answers[askRoute]; ok {
		u.Route = port.Pick{Value: c.Key, Confidence: c.Confidence}
	}
	if c, ok := answers[askAlso]; ok && c.Key == "yes" {
		u.Also = port.Pick{Value: c.Key, Confidence: c.Confidence}
	}
	if c, ok := answers[askProject]; ok {
		for i, name := range projectsOf(in.Rooms) {
			if c.Key == projectKey(i) {
				u.Project = port.Pick{Value: name, Confidence: c.Confidence}
			}
		}
	}
	return u
}

// statement is what the AI reads: the message, with the conversation before
// it, if any, so that "ได้เลย" or "ห้องนั้นราคาเท่าไหร่" can be understood.
func statement(in port.UnderstandInput) string {
	if len(in.History) == 0 {
		return in.Message
	}
	return "บทสนทนาก่อนหน้า:\n" + port.Transcript(in.History) + "\nข้อความล่าสุดของลูกค้า (ตอบคำถามเกี่ยวกับข้อความนี้ โดยใช้บทสนทนาก่อนหน้าเป็นบริบท): " + in.Message
}
