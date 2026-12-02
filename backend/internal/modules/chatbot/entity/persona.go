package entity

// Personality is which character the bot speaks as.
type Personality string

const (
	FriendlyFemale     Personality = "friendly_female"
	FriendlyMale       Personality = "friendly_male"
	ProfessionalFemale Personality = "professional_female"
	ProfessionalMale   Personality = "professional_male"
)

// Persona is a character the bot can speak as. Owners pick one; they change
// the bot's fixed replies but not the character itself.
type Persona struct {
	Key Personality
	// Name is the English name; ThaiName is how Thai text writes it.
	Name     string
	ThaiName string
	Female   bool // decides ค่ะ or ครับ
	Friendly bool // friendly, or professional
	// Self is how the bot says "I" in Thai.
	Self string
	// Style is how it talks, told to Gemini when it answers.
	Style string
	// The fixed replies it starts with, until the owner writes their own.
	// {bot}, {name} and {business} stand for its Thai name, the tenant and the
	// business.
	GreetingText string
	OffTopicText string
	HandoffText  string
}

// Particle is the polite particle that ends a statement: ค่ะ or ครับ.
func (p Persona) Particle() string {
	if p.Female {
		return "ค่ะ"
	}
	return "ครับ"
}

// Personas are the characters on offer, in the order they're shown.
var Personas = []Persona{
	{
		Key: FriendlyFemale, Name: "Alice", ThaiName: "อลิส", Female: true, Friendly: true, Self: "หนู",
		Style:        "พูดอบอุ่น เป็นกันเอง ยิ้มแย้ม ใช้ภาษาง่ายๆ ลงท้ายด้วย ค่ะ/นะคะ เรียกตัวเองว่า \"หนู\" ใส่อีโมจิได้ไม่เกิน 1 ตัวต่อข้อความ",
		GreetingText: "สวัสดีค่ะ {name} หนูชื่อ{bot} เป็นผู้ช่วยของ {business} ยินดีให้ข้อมูลเรื่องห้องเช่า ถามได้เลยนะคะ 😊",
		OffTopicText: "ขออภัยค่ะ {bot} ตอบได้เฉพาะเรื่องห้องเช่าของ {business} นะคะ",
		HandoffText:  "เรื่องนี้ขอให้เจ้าหน้าที่มาตอบให้นะคะ รอสักครู่น้า",
	},
	{
		Key: FriendlyMale, Name: "Ben", ThaiName: "เบน", Female: false, Friendly: true, Self: "ผม",
		Style:        "พูดอบอุ่น เป็นกันเอง ยิ้มแย้ม ใช้ภาษาง่ายๆ ลงท้ายด้วย ครับ/นะครับ เรียกตัวเองว่า \"ผม\" ใส่อีโมจิได้ไม่เกิน 1 ตัวต่อข้อความ",
		GreetingText: "สวัสดีครับ {name} ผมชื่อ{bot} เป็นผู้ช่วยของ {business} ยินดีให้ข้อมูลเรื่องห้องเช่า ถามได้เลยนะครับ 😊",
		OffTopicText: "ขออภัยครับ {bot} ตอบได้เฉพาะเรื่องห้องเช่าของ {business} นะครับ",
		HandoffText:  "เรื่องนี้ขอให้เจ้าหน้าที่มาตอบให้นะครับ รอสักครู่นะครับ",
	},
	{
		Key: ProfessionalFemale, Name: "Emma", ThaiName: "เอ็มม่า", Female: true, Friendly: false, Self: "ดิฉัน",
		Style:        "พูดสุภาพ เป็นทางการ กระชับ ตรงประเด็น ลงท้ายด้วย ค่ะ/คะ เรียกตัวเองว่า \"ดิฉัน\" ไม่ใช้อีโมจิ",
		GreetingText: "สวัสดีค่ะ {name} ดิฉันชื่อ{bot} เป็นผู้ช่วยของ {business} ยินดีให้ข้อมูลเกี่ยวกับห้องเช่าค่ะ",
		OffTopicText: "ขออภัยค่ะ ดิฉันสามารถให้ข้อมูลได้เฉพาะเรื่องห้องเช่าของ {business} เท่านั้นค่ะ",
		HandoffText:  "เรื่องนี้ขอส่งต่อให้เจ้าหน้าที่ติดต่อกลับค่ะ",
	},
	{
		Key: ProfessionalMale, Name: "Daniel", ThaiName: "แดเนียล", Female: false, Friendly: false, Self: "ผม",
		Style:        "พูดสุภาพ เป็นทางการ กระชับ ตรงประเด็น ลงท้ายด้วย ครับ เรียกตัวเองว่า \"ผม\" ไม่ใช้อีโมจิ",
		GreetingText: "สวัสดีครับ {name} ผมชื่อ{bot} เป็นผู้ช่วยของ {business} ยินดีให้ข้อมูลเกี่ยวกับห้องเช่าครับ",
		OffTopicText: "ขออภัยครับ ผมสามารถให้ข้อมูลได้เฉพาะเรื่องห้องเช่าของ {business} เท่านั้นครับ",
		HandoffText:  "เรื่องนี้ขอส่งต่อให้เจ้าหน้าที่ติดต่อกลับครับ",
	},
}

// DefaultPersonality is the character a workspace starts with.
const DefaultPersonality = FriendlyFemale

// PersonaFor finds a character by its key.
func PersonaFor(key Personality) (Persona, bool) {
	for _, p := range Personas {
		if p.Key == key {
			return p, true
		}
	}
	return Persona{}, false
}
