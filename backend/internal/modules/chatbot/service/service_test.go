package service_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	chatbotpg "rental-management/backend/internal/modules/chatbot/adapter/postgres"
	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
	"rental-management/backend/internal/modules/chatbot/service"
	userpg "rental-management/backend/internal/modules/user/adapter/postgres"
	userentity "rental-management/backend/internal/modules/user/entity"
	workspacepg "rental-management/backend/internal/modules/workspace/adapter/postgres"
	workspaceservice "rental-management/backend/internal/modules/workspace/service"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/database"
	"rental-management/backend/internal/platform/dbtest"
)

func ptr[T any](v T) *T { return &v }

type rooms struct{ listed []port.RoomInfo }

func (r *rooms) AllRooms(context.Context, uuid.UUID) ([]port.RoomInfo, error) {
	return slices.Clone(r.listed), nil
}

// planner answers each round with the next plan the test set, and records
// what it was asked.
type planner struct {
	plans []port.Plan
	err   error
	asked []port.PlanInput
	// translations are what Translate answers for a text; a text not in it
	// can't be translated. translated lists what it was asked.
	translations map[string]string
	translated   []string
}

func (p *planner) Translate(_ context.Context, text, lang string) (port.Translation, error) {
	p.translated = append(p.translated, lang+": "+text)
	if tr, ok := p.translations[text]; ok {
		return port.Translation{Text: tr, InputTokens: 100, OutputTokens: 20}, nil
	}
	return port.Translation{}, errors.New("no translation")
}

func (p *planner) Plan(_ context.Context, in port.PlanInput) (port.Plan, error) {
	p.asked = append(p.asked, in)
	if p.err != nil {
		return port.Plan{}, p.err
	}
	plan := p.plans[0]
	if len(p.plans) > 1 {
		p.plans = p.plans[1:]
	}
	plan.Model, plan.InputTokens, plan.OutputTokens = "gemini-test", 2000, 80
	return plan, nil
}

type fixture struct {
	db      *gorm.DB
	svc     *service.Service
	a, b    uuid.UUID
	rooms   *rooms
	planner *planner
}

func setup(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	db := dbtest.New(t)
	users := userpg.NewRepository(db)
	workspaces := workspaceservice.New(workspacepg.NewRepository(db), users, database.NewTxManager(db), time.Hour)
	u, err := users.UpsertByGoogleSub(ctx, &userentity.User{GoogleSub: "sub|owner", Email: "owner@example.com", Name: "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	var ids []uuid.UUID
	for _, name := range []string{"A", "B"} {
		m, err := workspaces.CreateWorkspace(ctx, u, name)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, m.WorkspaceID)
	}
	f := fixture{db: db, a: ids[0], b: ids[1], rooms: &rooms{}, planner: &planner{}}
	f.svc = service.New(chatbotpg.NewRepository(db), f.rooms, database.NewTxManager(db), f.planner, "gemini-test")
	return f
}

func wantKind(t *testing.T, err error, kind apperr.Kind) {
	t.Helper()
	if err == nil || apperr.KindOf(err) != kind {
		t.Fatalf("want %s error, got %v", kind, err)
	}
}

func reply(question string) entity.IntentDetails {
	return entity.IntentDetails{Question: question, ReplyText: "ตอบ " + question, Active: true}
}

func TestIntents(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	created, err := f.svc.CreateIntent(ctx, f.a, reply("  ถามเรื่องเลี้ยงสัตว์ เช่น เลี้ยงแมวได้ไหม "))
	if err != nil {
		t.Fatal(err)
	}
	if created.Question != "ถามเรื่องเลี้ยงสัตว์ เช่น เลี้ยงแมวได้ไหม" || !strings.HasPrefix(created.Key, "reply_") {
		t.Errorf("stored as %+v", created)
	}
	// Two replies can be about the same thing: there's no name to repeat.
	other, err := f.svc.CreateIntent(ctx, f.a, reply("ถามเรื่องเลี้ยงสัตว์ เช่น เลี้ยงแมวได้ไหม"))
	if err != nil || other.Key == created.Key {
		t.Fatalf("a second reply: %v %+v", err, other)
	}
	if err := f.svc.DeleteIntent(ctx, f.a, other.ID); err != nil {
		t.Fatal(err)
	}

	// Updating writes every field, and keeps the key.
	d := reply("Can I keep a dog?")
	d.Active = false
	updated, err := f.svc.UpdateIntent(ctx, f.a, created.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Active || updated.Question != "Can I keep a dog?" || updated.Key != created.Key {
		t.Errorf("update didn't replace fields: %+v", updated)
	}

	for name, bad := range map[string]func(*entity.IntentDetails){
		"no question":   func(d *entity.IntentDetails) { d.Question = " " },
		"long question": func(d *entity.IntentDetails) { d.Question = strings.Repeat("ก", entity.MaxQuestion+1) },
		"no reply":      func(d *entity.IntentDetails) { d.ReplyText = "" },
		"unfinished":    func(d *entity.IntentDetails) { d.ReplyText = "ค่าไฟ __ บาท" },
	} {
		d := reply("x")
		bad(&d)
		if _, err := f.svc.CreateIntent(ctx, f.a, d); apperr.KindOf(err) != apperr.KindValidation {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A blank is fine while the reply is switched off, so it can be written in stages.
	draft := reply("ร่าง")
	draft.Active, draft.ReplyText = false, "ค่าไฟ __ บาท"
	if _, err := f.svc.CreateIntent(ctx, f.a, draft); err != nil {
		t.Errorf("a draft with blanks: %v", err)
	}

	// Another workspace can't touch it.
	_, err = f.svc.UpdateIntent(ctx, f.b, created.ID, reply("mine"))
	wantKind(t, err, apperr.KindNotFound)
	wantKind(t, f.svc.DeleteIntent(ctx, f.b, created.ID), apperr.KindNotFound)
	if err := f.svc.DeleteIntent(ctx, f.a, created.ID); err != nil {
		t.Fatal(err)
	}
	if left, err := f.svc.ListIntents(ctx, f.a); err != nil || len(left) != 1 {
		t.Fatalf("%d replies left (%v)", len(left), err)
	}

	for n := 1; n < entity.MaxIntents; n++ {
		if _, err := f.svc.CreateIntent(ctx, f.a, reply(strconv.Itoa(n))); err != nil {
			t.Fatal(err)
		}
	}
	_, err = f.svc.CreateIntent(ctx, f.a, reply("one too many"))
	wantKind(t, err, apperr.KindValidation)
}

func TestSettings(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	s, err := f.svc.GetSettings(ctx, f.a)
	if err != nil || *s != entity.DefaultSettings(f.a) {
		t.Fatalf("defaults: %+v %v", s, err)
	}
	custom := entity.DefaultSettings(f.a)
	custom.Knowledge = " ค่าไฟ 8 บาท "
	for _, greeting := range []string{" สวัสดีค่ะ ", "ดีค่ะ"} { // saved, then replaced
		custom.GreetingText = greeting
		saved, err := f.svc.UpdateSettings(ctx, custom)
		if err != nil || saved.GreetingText != strings.TrimSpace(greeting) || saved.Knowledge != "ค่าไฟ 8 บาท" {
			t.Fatalf("save %q: %+v %v", greeting, saved, err)
		}
	}
	if other, _ := f.svc.GetSettings(ctx, f.b); *other != entity.DefaultSettings(f.b) {
		t.Errorf("B got A's settings: %+v", other)
	}

	// The replies the owner didn't write follow the character; the ones they did stay.
	daniel := entity.WithPersona(entity.DefaultSettings(f.a), entity.ProfessionalMale)
	daniel.Knowledge, daniel.GreetingText = "x", "สวัสดีครับ จาก {business}"
	saved, err := f.svc.UpdateSettings(ctx, daniel)
	if err != nil || saved.Personality != entity.ProfessionalMale || saved.GreetingText != "สวัสดีครับ จาก {business}" {
		t.Fatalf("a character with a reply of their own: %+v %v", saved, err)
	}
	ben := entity.Personas[1]
	switched := *saved
	switched.Personality, switched.OffTopicText, switched.HandoffText = ben.Key, ben.OffTopicText, ben.HandoffText
	if got, err := f.svc.UpdateSettings(ctx, switched); err != nil || got.Personality != entity.FriendlyMale || got.GreetingText != "สวัสดีครับ จาก {business}" ||
		got.OffTopicText != ben.OffTopicText || got.HandoffText != ben.HandoffText {
		t.Errorf("switching: %+v %v", got, err)
	}
	// Saved as the character's own, the reply moves with it when they change characters again.
	var raw chatbotpg.Settings
	if err := f.db.Where("workspace_id = ?", f.a).Take(&raw).Error; err != nil || raw.OffTopicText != nil || raw.HandoffText != nil || raw.GreetingText == nil {
		t.Errorf("stored: %+v %v", raw, err)
	}
	for name, bad := range map[string]func(*entity.Settings){
		"no character": func(s *entity.Settings) { s.Personality = "grok" },
	} {
		s := entity.DefaultSettings(f.a)
		bad(&s)
		if _, err := f.svc.UpdateSettings(ctx, s); apperr.KindOf(err) != apperr.KindValidation {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, bad := range map[string]func(*entity.Settings){
		"no greeting":   func(s *entity.Settings) { s.GreetingText = " " },
		"no off topic":  func(s *entity.Settings) { s.OffTopicText = "" },
		"no handoff":    func(s *entity.Settings) { s.HandoffText = "" },
		"long business": func(s *entity.Settings) { s.Knowledge = strings.Repeat("ก", entity.MaxKnowledge+1) },
	} {
		s := entity.DefaultSettings(f.a)
		bad(&s)
		if _, err := f.svc.UpdateSettings(ctx, s); apperr.KindOf(err) != apperr.KindValidation {
			t.Errorf("%s: %v", name, err)
		}
	}
}

var (
	studio    = port.RoomInfo{ID: uuid.New(), PropertyName: "สาทร สกาย", Number: "205", Type: "studio", Status: "available", Rent: ptr[int64](850000)}
	penthouse = port.RoomInfo{ID: uuid.New(), PropertyName: "สาทร สกาย", Number: "3001", Type: "penthouse", Status: "available", Rent: ptr[int64](8500000)}
	asok      = port.RoomInfo{ID: uuid.New(), PropertyName: "อโศก การ์เด้น", Number: "2108", Type: "two_bedroom", Status: "available", Rent: ptr[int64](3800000)}
	taken     = port.RoomInfo{ID: uuid.New(), PropertyName: "อโศก การ์เด้น", Number: "712", Type: "studio", Status: "occupied", Rent: ptr[int64](900000)}
)

// respond answers a message as if the AI decided the plans given, one a round.
func (f fixture) respond(t *testing.T, message string, plans ...port.Plan) *port.Outcome {
	t.Helper()
	f.planner.plans, f.planner.asked, f.planner.err = plans, nil, nil
	got, err := f.svc.Respond(context.Background(), f.a, "หอสุขใจ", message, nil)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestRespondWithFixedReplies(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.rooms.listed = []port.RoomInfo{studio, penthouse, asok, taken}
	pets, err := f.svc.CreateIntent(ctx, f.a, entity.IntentDetails{Question: "ถามเรื่องเลี้ยงสัตว์", ReplyText: "เลี้ยงแมวได้ค่ะ {name} จาก {business}", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	off := reply("ปิดอยู่")
	off.Active = false
	if _, err := f.svc.CreateIntent(ctx, f.a, off); err != nil {
		t.Fatal(err)
	}

	// The owner's reply is sent as written.
	got := f.respond(t, "เลี้ยงแมวได้ไหมคะ", port.Plan{Action: port.ActionCustom, Custom: pets.Key, Lang: "th"})
	if got.Action != port.ActionCustom || got.Reply.Text != "เลี้ยงแมวได้ค่ะ คุณลูกค้า จาก หอสุขใจ" {
		t.Errorf("custom: %+v", got)
	}
	// The AI is told only of the replies that are on, the properties there are rooms for, and today.
	in := f.planner.asked[0]
	if len(in.Customs) != 1 || in.Customs[0].Question != "ถามเรื่องเลี้ยงสัตว์" || len(in.Properties) != 2 || in.Message != "เลี้ยงแมวได้ไหมคะ" || in.Today.IsZero() {
		t.Errorf("asked %+v", in)
	}
	if p := in.Properties[0]; p.Name != "สาทร สกาย" || p.Free != 2 || p.Total != 2 || *p.RentLow != 850000 || *p.RentHigh != 8500000 {
		t.Errorf("property: %+v", p)
	}
	// An English question gets the owner's reply translated, with the names put in.
	pets_th := "เลี้ยงแมวได้ค่ะ {name} จาก {business}"
	f.planner.translations = map[string]string{pets_th: "Hello {name}, cats are welcome at {business}. {bot} will help!"}
	if got = f.respond(t, "Can I keep a cat?", port.Plan{Action: port.ActionCustom, Custom: pets.Key, Lang: "en"}); got.Action != port.ActionCustom ||
		got.Reply.Text != "Hello, cats are welcome at หอสุขใจ. Alice will help!" || f.planner.translated[len(f.planner.translated)-1] != "en: "+pets_th {
		t.Errorf("English custom: %+v %v", got, f.planner.translated)
	}
	if got.InputTokens != 2100 {
		t.Errorf("the translation's tokens aren't counted: %d", got.InputTokens)
	}
	// Without a translation, or with one that can't be trusted, the owner's own words go: when it's
	// still Thai, the customer's own message sent back, or has a figure the reply hasn't.
	for name, tr := range map[string]string{"": "", "thai": "ได้ค่ะ", "echo": "Can I keep a cat?", "figure": "Cats are welcome, deposit 9,000 baht"} {
		f.planner.translations = map[string]string{pets_th: tr}
		if got = f.respond(t, "Can I keep a cat?", port.Plan{Action: port.ActionCustom, Custom: pets.Key, Lang: "en"}); got.Reply.Text != "เลี้ยงแมวได้ค่ะ คุณลูกค้า จาก หอสุขใจ" {
			t.Errorf("untrusted %q: %q", name, got.Reply.Text)
		}
	}
	// A reply the owner wrote in English, asked in Thai, is translated to Thai.
	english, err := f.svc.CreateIntent(ctx, f.a, entity.IntentDetails{Question: "Parking", ReplyText: "Parking is 1,500 baht a month.", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	f.planner.translations = map[string]string{"Parking is 1,500 baht a month.": "ค่าจอดรถ 1,500 บาทต่อเดือนค่ะ"}
	if got = f.respond(t, "จอดรถเท่าไหร่", port.Plan{Action: port.ActionCustom, Custom: english.Key, Lang: "th"}); got.Reply.Text != "ค่าจอดรถ 1,500 บาทต่อเดือนค่ะ" {
		t.Errorf("Thai from English: %q", got.Reply.Text)
	}
	f.planner.translations = nil
	if got = f.respond(t, "parking?", port.Plan{Action: port.ActionCustom, Custom: english.Key, Lang: "en"}); got.Reply.Text != "Parking is 1,500 baht a month." {
		t.Errorf("English from English: %q", got.Reply.Text)
	}
	// A reply that doesn't exist, or is off, isn't sent.
	if got = f.respond(t, "x", port.Plan{Action: port.ActionCustom, Custom: "nope"}); got.Action != port.ActionHandoff || got.Reason != port.ReasonNoAnswer {
		t.Errorf("unknown custom: %+v", got)
	}

	// The character's fixed replies.
	for action, want := range map[port.Action]string{
		port.ActionGreeting: "สวัสดีค่ะ คุณลูกค้า 😊 หนูชื่ออลิส เป็นผู้ช่วยของ หอสุขใจ ยินดีให้ข้อมูลเรื่องห้องเช่า อยากดูห้องแบบไหนบอกหนูได้เลยนะคะ",
		port.ActionOffTopic: "ขออภัยนะคะ อลิส ตอบได้เฉพาะเรื่องห้องเช่าของ หอสุขใจ ค่ะ 🙏",
		port.ActionGoodbye:  "ยินดีให้บริการค่ะ คุณลูกค้า 😊 ถ้าสนใจห้องไหนเพิ่มเติม ทักหาอลิสได้ตลอดเลยนะคะ",
	} {
		if got = f.respond(t, "x", port.Plan{Action: action, Lang: "th"}); got.Action != action || got.Reply.Text != want {
			t.Errorf("%s: %q", action, got.Reply.Text)
		}
	}
	// Someone writing in English gets the character's replies in English, with no asking.
	f.planner.translated = nil
	if got = f.respond(t, "hello", port.Plan{Action: port.ActionGreeting, Lang: "en"}); got.Reply.Text != "Hello! I'm Alice, หอสุขใจ's assistant. Ask me anything about our rooms." {
		t.Errorf("English greeting: %q", got.Reply.Text)
	}
	if got = f.respond(t, "talk to someone", port.Plan{Action: port.ActionHandoff, Handoff: port.ReasonAskedPerson, Lang: "en"}); got.Reply.Text != "Let me pass this to our staff. They'll get back to you shortly." {
		t.Errorf("English handoff: %q", got.Reply.Text)
	}
	if len(f.planner.translated) != 0 {
		t.Errorf("asked to translate the character's own replies: %v", f.planner.translated)
	}
	// The customer isn't named in English, and a Thai name in a sentence is no worse for it.
	custom := entity.DefaultSettings(f.a)
	custom.GoodbyeText = "ยินดีให้บริการค่ะ {name} 😊 ถ้าสนใจห้องไหนเพิ่มเติม ทักหา{bot}ได้ตลอดเลยนะคะ ขอบคุณที่ใช้บริการ"
	if _, err := f.svc.UpdateSettings(ctx, custom); err != nil {
		t.Fatal(err)
	}
	f.planner.translations = map[string]string{custom.GoodbyeText: "Thank you for using our service, {name} 😊 See you at {business}."}
	if got = f.respond(t, "bye", port.Plan{Action: port.ActionGoodbye, Lang: "en"}); got.Reply.Text != "Thank you for using our service 😊 See you at หอสุขใจ." {
		t.Errorf("owner's goodbye in English: %q", got.Reply.Text)
	}
	// A translation fails: the character's own English stands in.
	f.planner.translations = nil
	if got = f.respond(t, "bye", port.Plan{Action: port.ActionGoodbye, Lang: "en"}); got.Reply.Text != "You're welcome! Message us any time if you'd like to see a room." {
		t.Errorf("goodbye without a translation: %q", got.Reply.Text)
	}
	// A Thai particle on an English sentence the AI wrote is dropped.
	if got = f.respond(t, "deposit?", port.Plan{Action: port.ActionReply, Lang: "en", Text: "Room 3001 at สาทร สกาย costs 85,000 THBค่ะ ✨"}); got.Reply.Text != "Room 3001 at สาทร สกาย costs 85,000 THB ✨" {
		t.Errorf("particle: %q", got.Reply.Text)
	}

	// Haggling and asking for a person go to a person; so does a reason the AI made up.
	for reason, want := range map[port.Reason]port.Reason{port.ReasonNegotiate: port.ReasonNegotiate, port.ReasonAskedPerson: port.ReasonAskedPerson, "whatever": port.ReasonNoAnswer} {
		got = f.respond(t, "ลดได้ไหม", port.Plan{Action: port.ActionHandoff, Handoff: reason, Lang: "th"})
		if got.Action != port.ActionHandoff || got.Reason != want || got.Reply.Text != "เรื่องนี้หนูขอให้เจ้าหน้าที่มาตอบให้นะคะ รอสักครู่น้า 🙏" {
			t.Errorf("%s: %+v", reason, got)
		}
	}
	// The AI couldn't be reached: a person answers.
	f.planner.err = errors.New("down")
	if got, err = f.svc.Respond(ctx, f.a, "หอสุขใจ", "x", nil); err != nil || got.Action != port.ActionHandoff || got.Reason != port.ReasonAIFails || got.Rounds != 1 {
		t.Errorf("AI down: %+v %v", got, err)
	}
	// An English message gets an English handoff even then; a Thai one, Thai.
	if got, err = f.svc.Respond(ctx, f.a, "หอสุขใจ", "Can I keep a cat?", nil); err != nil || got.Reply.Text != "Let me pass this to our staff. They'll get back to you shortly." {
		t.Errorf("AI down, English: %+v %v", got, err)
	}
	if got, err = f.svc.Respond(ctx, f.a, "หอสุขใจ", "เลี้ยงแมวได้ไหม", nil); err != nil || got.Reply.Text != "เรื่องนี้หนูขอให้เจ้าหน้าที่มาตอบให้นะคะ รอสักครู่น้า 🙏" {
		t.Errorf("AI down, Thai: %+v %v", got, err)
	}
}

func TestRespondWithAnswers(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.rooms.listed = []port.RoomInfo{studio, penthouse, asok, taken}
	settings := entity.DefaultSettings(f.a)
	settings.Knowledge = "ค่าไฟหน่วยละ 8 บาท ค่าน้ำเหมาจ่าย 150 บาท"
	if _, err := f.svc.UpdateSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	// An answer from the facts is sent.
	got := f.respond(t, "ค่าน้ำเท่าไหร่", port.Plan{Action: port.ActionReply, Lang: "th", Text: "ค่าน้ำเหมาจ่าย 150 บาทค่ะ สนใจนัดชมห้องไหมคะ"})
	if got.Action != port.ActionReply || got.Reply.Text != "ค่าน้ำเหมาจ่าย 150 บาทค่ะ สนใจนัดชมห้องไหมคะ" || got.Rounds != 1 || got.InputTokens != 2000 {
		t.Errorf("answer: %+v", got)
	}
	// A figure that's in no fact isn't; nor is nothing.
	if got = f.respond(t, "ค่าส่วนกลางเท่าไหร่", port.Plan{Action: port.ActionReply, Text: "ค่าส่วนกลาง 1,500 บาทค่ะ"}); got.Action != port.ActionHandoff || got.Reason != port.ReasonMadeUp {
		t.Errorf("made up: %+v", got)
	}
	if got = f.respond(t, "x", port.Plan{Action: port.ActionReply}); got.Action != port.ActionHandoff || got.Reason != port.ReasonNoAnswer {
		t.Errorf("empty: %+v", got)
	}

	// Needing a room's details, the AI is asked again with them.
	ask := port.Plan{Action: port.ActionReply, NeedRooms: []string{"3001"}}
	answer := port.Plan{Action: port.ActionReply, Lang: "th", Text: "ห้อง 3001 ค่าเช่า 85,000 บาทค่ะ"}
	got = f.respond(t, "3001 ค่าเช่าเท่าไหร่", ask, answer)
	if got.Rounds != 2 || got.InputTokens != 4000 || got.Action != port.ActionReply || got.Reply.Text != answer.Text {
		t.Errorf("second round: %+v", got)
	}
	if second := f.planner.asked[1]; len(second.Details) != 1 || second.Details[0].Number != "3001" || len(f.planner.asked[0].Details) != 0 {
		t.Errorf("details: %+v", second.Details)
	}
	// A room nobody has is said so, without asking again.
	got = f.respond(t, "999 ค่าเช่าเท่าไหร่", port.Plan{Action: port.ActionReply, NeedRooms: []string{"999"}})
	if got.Rounds != 1 || got.Reason != port.ReasonNotFound || !strings.Contains(got.Reply.Text, "ไม่พบห้อง 999") {
		t.Errorf("no such room: %+v", got)
	}
}

func TestRespondWithRooms(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	lat, lng := 13.72, 100.53
	sathorn := studio
	sathorn.Address, sathorn.Latitude, sathorn.Longitude = "ถนนสาทรใต้ เขตสาทร", &lat, &lng
	sathorn.Photos = []string{"https://x/1.jpg", "https://x/2.jpg"}
	f.rooms.listed = []port.RoomInfo{sathorn, penthouse, asok, taken}
	rooms := func(filters port.Filters, text string) port.Plan {
		return port.Plan{Action: port.ActionRooms, Filters: filters, Lang: "th", Text: text}
	}

	// Rooms are found by the code, said by the code, and pushed for a viewing.
	got := f.respond(t, "สาทร สกายว่างไหม", rooms(port.Filters{Property: "สาทร สกาย"}, ""))
	if got.Action != port.ActionRooms || len(got.Reply.Rooms) != 2 || !strings.HasSuffix(got.Reply.Text, "สนใจนัดชมห้องไหมคะ") {
		t.Errorf("rooms: %+v", got.Reply)
	}
	// What else the message asked, the AI answers after them, and pushes the sale itself.
	got = f.respond(t, "205 ว่างไหม ค่าไฟเท่าไหร่", rooms(port.Filters{RoomNumbers: []string{"205"}}, "ส่วนค่าไฟหน่วยละ 8 บาทค่ะ นัดชมวันไหนดีคะ"))
	if len(got.Reply.Rooms) != 1 || !strings.HasSuffix(got.Reply.Text, "\nส่วนค่าไฟหน่วยละ 8 บาทค่ะ นัดชมวันไหนดีคะ") || strings.Contains(got.Reply.Text, "สนใจนัดชมห้องไหม") {
		t.Errorf("rooms and more: %q", got.Reply.Text)
	}
	// ...unless it made a figure up: then just the rooms.
	got = f.respond(t, "205 ว่างไหม ค่าส่วนกลางเท่าไหร่", rooms(port.Filters{RoomNumbers: []string{"205"}}, "ค่าส่วนกลาง 1,500 บาทค่ะ"))
	if strings.Contains(got.Reply.Text, "1,500") || !strings.HasSuffix(got.Reply.Text, "สนใจนัดชมห้องไหมคะ") {
		t.Errorf("made up: %q", got.Reply.Text)
	}
	// Other properties than the one talked about.
	got = f.respond(t, "ได้ค่ะ", rooms(port.Filters{ExceptProperty: "สาทร สกาย"}, ""))
	if len(got.Reply.Rooms) != 1 || got.Reply.Rooms[0].PropertyName != "อโศก การ์เด้น" {
		t.Errorf("others: %+v", got.Reply)
	}
	// In English, the code's own sentences are English.
	got = f.respond(t, "is 205 free?", port.Plan{Action: port.ActionRooms, Filters: port.Filters{RoomNumbers: []string{"205"}}, Lang: "en"})
	if got.Reply.Text != "Room 205 (สาทร สกาย · Studio · 8,500 THB) is available. Would you like to book a viewing?" {
		t.Errorf("English: %q", got.Reply.Text)
	}

	// Photos of a room; without a room, its cards; without photos, a person.
	if got = f.respond(t, "ขอรูป 205", port.Plan{Action: port.ActionPhotos, Filters: port.Filters{RoomNumbers: []string{"205"}}, Lang: "th"}); got.Action != port.ActionPhotos || len(got.Reply.Photos) != 2 {
		t.Errorf("photos: %+v", got.Reply)
	}
	if got = f.respond(t, "ขอรูป", port.Plan{Action: port.ActionPhotos, Lang: "th"}); got.Action != port.ActionRooms {
		t.Errorf("photos of no room: %+v", got)
	}
	if got = f.respond(t, "ขอรูป 3001", port.Plan{Action: port.ActionPhotos, Filters: port.Filters{RoomNumbers: []string{"3001"}}}); got.Action != port.ActionHandoff || got.Reason != port.ReasonNoPhotos {
		t.Errorf("no photos: %+v", got)
	}
	// Where a property is.
	if got = f.respond(t, "อยู่ไหน", port.Plan{Action: port.ActionLocation, Filters: port.Filters{Property: "สาทร สกาย"}}); got.Reply.Location == nil || got.Reply.Location.Latitude != lat {
		t.Errorf("location: %+v", got.Reply)
	}
	if got = f.respond(t, "อยู่ไหน", port.Plan{Action: port.ActionLocation, Filters: port.Filters{Property: "อโศก การ์เด้น"}}); got.Action != port.ActionHandoff || got.Reason != port.ReasonNoLocation {
		t.Errorf("no location: %+v", got)
	}

	// Another character words it as a man would.
	if _, err := f.svc.UpdateSettings(ctx, entity.WithPersona(entity.DefaultSettings(f.a), entity.ProfessionalMale)); err != nil {
		t.Fatal(err)
	}
	if got = f.respond(t, "205 ว่างไหม", rooms(port.Filters{RoomNumbers: []string{"205"}}, "")); !strings.HasSuffix(got.Reply.Text, "ยังว่างอยู่ครับ สนใจนัดเข้าชมห้องไหมครับ") {
		t.Errorf("Daniel: %q", got.Reply.Text)
	}
	if f.planner.asked[0].Settings.Personality != entity.ProfessionalMale {
		t.Error("the AI should be told who it is")
	}
}

func TestRespondRemembers(t *testing.T) {
	f := setup(t)
	f.rooms.listed = []port.RoomInfo{studio}
	f.planner.plans = []port.Plan{{Action: port.ActionReply, Lang: "th", Text: "ได้เลยค่ะ วันไหนสะดวกคะ"}}
	var long []port.Turn
	for range 30 {
		long = append(long, port.Turn{FromTenant: true, Text: "ก"})
	}
	if _, err := f.svc.Respond(context.Background(), f.a, "หอสุขใจ", "ได้เลย", long); err != nil {
		t.Fatal(err)
	}
	if got := f.planner.asked[0].History; len(got) != port.MaxHistory {
		t.Errorf("kept %d turns", len(got))
	}
}

func TestRespondWithoutAI(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	blind := service.New(chatbotpg.NewRepository(f.db), f.rooms, database.NewTxManager(f.db), nil, "")
	if _, err := blind.Respond(ctx, f.a, "หอสุขใจ", "มีห้องว่างไหม", nil); apperr.KindOf(err) != apperr.KindValidation {
		t.Errorf("no AI: %v", err)
	}
	if blind.Capabilities().AI != "" || f.svc.Capabilities().AI != "gemini-test" {
		t.Error("capabilities")
	}
	for _, bad := range []string{"", "   ", strings.Repeat("ก", entity.MaxMessageText+1)} {
		if _, err := f.svc.Respond(ctx, f.a, "หอสุขใจ", bad, nil); apperr.KindOf(err) != apperr.KindValidation {
			t.Errorf("%q: %v", bad, err)
		}
	}
}
