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

// understander answers with whatever the test sets, and records what it was given.
type understander struct {
	got   port.Understanding
	err   error
	asked port.UnderstandInput
}

func (u *understander) Understand(_ context.Context, in port.UnderstandInput) (port.Understanding, error) {
	u.asked = in
	return u.got, u.err
}

type answerer struct {
	got   port.Answer
	err   error
	calls int
	asked port.AnswerInput
}

func (a *answerer) Answer(_ context.Context, in port.AnswerInput) (port.Answer, error) {
	a.calls++
	a.asked = in
	return a.got, a.err
}

type fixture struct {
	db           *gorm.DB
	svc          *service.Service
	a, b         uuid.UUID
	rooms        *rooms
	understander *understander
	answerer     *answerer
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
	f := fixture{db: db, a: ids[0], b: ids[1], rooms: &rooms{}, understander: &understander{}, answerer: &answerer{}}
	f.svc = service.New(chatbotpg.NewRepository(db), f.rooms, database.NewTxManager(db), f.understander, "jev", f.answerer)
	return f
}

func wantKind(t *testing.T, err error, kind apperr.Kind) {
	t.Helper()
	if err == nil || apperr.KindOf(err) != kind {
		t.Fatalf("want %s error, got %v", kind, err)
	}
}

func reply(name string) entity.IntentDetails {
	return entity.IntentDetails{Name: name, Examples: []string{"ถาม" + name}, ReplyText: "ตอบ " + name, Active: true}
}

func TestIntents(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	d := reply("  สัตว์เลี้ยง ")
	d.Examples = []string{" เลี้ยงแมวได้ไหม ", "", "เลี้ยงแมวได้ไหม", "หมาล่ะ"}
	created, err := f.svc.CreateIntent(ctx, f.a, d)
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "สัตว์เลี้ยง" || len(created.Examples) != 2 || !strings.HasPrefix(created.Key, "reply_") {
		t.Errorf("stored as %+v", created)
	}
	_, err = f.svc.CreateIntent(ctx, f.a, reply("สัตว์เลี้ยง"))
	wantKind(t, err, apperr.KindConflict)
	if _, err := f.svc.CreateIntent(ctx, f.b, reply("สัตว์เลี้ยง")); err != nil {
		t.Fatalf("same name in another workspace: %v", err)
	}

	// Updating writes every field, and keeps the key.
	d = reply("สัตว์เลี้ยง")
	d.Active, d.Examples = false, []string{"หมาได้ไหม"}
	updated, err := f.svc.UpdateIntent(ctx, f.a, created.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Active || len(updated.Examples) != 1 || updated.Key != created.Key {
		t.Errorf("update didn't replace fields: %+v", updated)
	}

	for name, bad := range map[string]func(*entity.IntentDetails){
		"no name":      func(d *entity.IntentDetails) { d.Name = " " },
		"long name":    func(d *entity.IntentDetails) { d.Name = strings.Repeat("ก", entity.MaxIntentName+1) },
		"no examples":  func(d *entity.IntentDetails) { d.Examples = []string{" "} },
		"no reply":     func(d *entity.IntentDetails) { d.ReplyText = "" },
		"unfinished":   func(d *entity.IntentDetails) { d.ReplyText = "ค่าไฟ __ บาท" },
		"long example": func(d *entity.IntentDetails) { d.Examples = []string{strings.Repeat("ก", entity.MaxExample+1)} },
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
	studio    = port.RoomInfo{ID: uuid.New(), ProjectName: "สาทร สกาย", Number: "205", Type: "studio", Status: "available", Rent: ptr[int64](850000)}
	penthouse = port.RoomInfo{ID: uuid.New(), ProjectName: "สาทร สกาย", Number: "3001", Type: "penthouse", Status: "available", Rent: ptr[int64](8500000)}
	asok      = port.RoomInfo{ID: uuid.New(), ProjectName: "อโศก การ์เด้น", Number: "2108", Type: "two_bedroom", Status: "available", Rent: ptr[int64](3800000)}
	taken     = port.RoomInfo{ID: uuid.New(), ProjectName: "อโศก การ์เด้น", Number: "712", Type: "studio", Status: "occupied", Rent: ptr[int64](900000)}
)

func pick(value string, confidence float64) port.Pick {
	return port.Pick{Value: value, Confidence: confidence}
}

func TestRespond(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.rooms.listed = []port.RoomInfo{studio, penthouse, asok, taken}
	pets, err := f.svc.CreateIntent(ctx, f.a, entity.IntentDetails{Name: "สัตว์เลี้ยง", Examples: []string{"เลี้ยงแมวได้ไหม"}, ReplyText: "เลี้ยงแมวได้ค่ะ {name} จาก {business}", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	off := reply("ปิดอยู่")
	off.Active = false
	if _, err := f.svc.CreateIntent(ctx, f.a, off); err != nil {
		t.Fatal(err)
	}
	respond := func(message string, u port.Understanding) (*port.Outcome, error) {
		f.understander.got = u
		return f.svc.Respond(ctx, f.a, "หอสุขใจ", message, nil)
	}

	// 1. A custom reply the owner set is sent as written, whatever else the AI thinks.
	got, err := respond("เลี้ยงแมวได้ไหมคะ", port.Understanding{Custom: pick(pets.Key, 0.95), Route: pick("room_search", 0.99)})
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != port.PathCustom || got.CustomName != "สัตว์เลี้ยง" || got.Reply.Text != "เลี้ยงแมวได้ค่ะ คุณลูกค้า จาก หอสุขใจ" || f.answerer.calls != 0 {
		t.Errorf("custom: %+v", got)
	}
	// The AI is offered only replies that are on, and the projects there are rooms for.
	if len(f.understander.asked.Customs) != 1 || f.understander.asked.Customs[0].Name != "สัตว์เลี้ยง" ||
		len(f.understander.asked.Rooms) != 4 || f.understander.asked.Message != "เลี้ยงแมวได้ไหมคะ" {
		t.Errorf("asked %+v", f.understander.asked)
	}
	// Not sure enough, it's not used.
	got, _ = respond("x", port.Understanding{Custom: pick(pets.Key, 0.5), Route: pick("greeting", 0.9)})
	if got.Path != port.PathGreeting {
		t.Errorf("an unsure custom match should not win: %+v", got.Path)
	}

	// Another character words the fixed replies and the answers as a man would.
	daniel := entity.WithPersona(entity.DefaultSettings(f.a), entity.ProfessionalMale)
	if _, err := f.svc.UpdateSettings(ctx, daniel); err != nil {
		t.Fatal(err)
	}
	if got, _ = respond("สวัสดี", port.Understanding{Route: pick("greeting", 0.9)}); got.Reply.Text != "สวัสดีครับ คุณลูกค้า ผมชื่อแดเนียล เป็นผู้ช่วยของ หอสุขใจ ให้ข้อมูลเกี่ยวกับห้องเช่าได้ครับ สอบถามเรื่องไหนครับ" {
		t.Errorf("Daniel's greeting: %q", got.Reply.Text)
	}
	if got, _ = respond("205 ว่างไหม", port.Understanding{Route: pick("room_search", 0.9)}); !strings.HasSuffix(got.Reply.Text, "ยังว่างอยู่ครับ สนใจนัดเข้าชมห้องไหมครับ") {
		t.Errorf("Daniel's answer: %q", got.Reply.Text)
	}
	f.answerer.got = port.Answer{Answerable: true, Text: "ได้ครับ"}
	respond("เลี้ยงสัตว์ได้ไหม", port.Understanding{Route: pick("rental_question", 0.9)})
	if f.answerer.asked.Persona.Key != entity.ProfessionalMale {
		t.Errorf("Gemini should be told who it is: %+v", f.answerer.asked.Persona)
	}
	f.answerer.got, f.answerer.calls = port.Answer{}, 0
	if _, err := f.svc.UpdateSettings(ctx, entity.DefaultSettings(f.a)); err != nil {
		t.Fatal(err)
	}

	// Greeting and off-topic are fixed replies.
	if got, _ = respond("สวัสดี", port.Understanding{Route: pick("greeting", 0.9)}); got.Path != port.PathGreeting ||
		got.Reply.Text != "สวัสดีค่ะ คุณลูกค้า 😊 หนูชื่ออลิส เป็นผู้ช่วยของ หอสุขใจ ยินดีให้ข้อมูลเรื่องห้องเช่า อยากดูห้องแบบไหนบอกหนูได้เลยนะคะ" {
		t.Errorf("greeting: %+v", got.Reply)
	}
	if got, _ = respond("หุ้นตัวไหนดี", port.Understanding{Route: pick("off_topic", 0.9)}); got.Path != port.PathOffTopic ||
		got.Reply.Text != "ขออภัยนะคะ อลิส ตอบได้เฉพาะเรื่องห้องเช่าของ หอสุขใจ ค่ะ 🙏" || f.answerer.calls != 0 {
		t.Errorf("off topic: %+v", got.Reply)
	}

	// 2. A question about rooms is answered from the database, without Gemini:
	// the project the AI picked, and what the code reads from the message.
	search := func(message string, project port.Pick) *port.Outcome {
		got, _ := respond(message, port.Understanding{Route: pick("room_search", 0.9), Project: project})
		return got
	}
	got = search("สตูดิโอที่สาทรสกาย ยังว่างไหม", pick("สาทร สกาย", 0.9))
	if got.Path != port.PathSearch || got.Filters.Project != "สาทร สกาย" || got.Filters.RoomType != "studio" ||
		len(got.Reply.Rooms) != 1 || got.Reply.Rooms[0].Number != "205" || !strings.Contains(got.Reply.Text, "ห้อง 205 (สาทร สกาย · สตูดิโอ · 8,500 บาท) ยังว่างอยู่เลยค่ะ ✨") {
		t.Errorf("search: %+v %+v", got.Reply, got.Filters)
	}
	// A project the AI wasn't sure of doesn't count, so it asks which.
	if got = search("ยังว่างไหมคะ", pick("สาทร สกาย", 0.4)); got.Filters.Project != "" || got.Reply.Text != "สนใจโครงการไหนดีคะ" || len(got.Reply.QuickReplies) != 2 {
		t.Errorf("unsure project: %+v", got.Reply)
	}
	// A room is found by its number whatever its status.
	if got = search("712 ยังอยู่ไหม", port.Pick{}); len(got.Reply.Rooms) != 1 || !strings.Contains(got.Reply.Text, "ห้อง 712") || !strings.Contains(got.Reply.Text, "มีผู้เช่าอยู่") {
		t.Errorf("by number: %+v", got.Reply)
	}
	// One nobody has is for a person to check.
	if got = search("ห้อง 4040 ว่างไหม", port.Pick{}); got.Reason != port.ReasonNotFound || len(got.Reply.Rooms) != 0 {
		t.Errorf("unknown room: %+v", got)
	}
	f.rooms.listed = []port.RoomInfo{taken}
	if got = search("มีห้องว่างไหม", port.Pick{}); !strings.HasPrefix(got.Reply.Text, "ห้อง 712") {
		t.Errorf("only one project, with one room taken: %+v", got.Reply)
	}
	f.rooms.listed = []port.RoomInfo{studio, penthouse, asok, taken}
	if f.answerer.calls != 0 {
		t.Errorf("room searches don't need Gemini (%d calls)", f.answerer.calls)
	}

	// 3. Other questions go to Gemini, which answers in plain text, with the
	// rooms of the project the AI took the message to be about.
	f.answerer.got = port.Answer{Answerable: true, Text: "ห้อง 205 ค่าเช่า 8,500 บาทค่ะ", Model: "gemini-test"}
	got, _ = respond("ห้อง 205 ค่าเช่าเท่าไหร่", port.Understanding{Route: pick("rental_question", 0.9), Project: pick("สาทร สกาย", 0.9)})
	if got.Path != port.PathAnswer || got.Reply.Text != "ห้อง 205 ค่าเช่า 8,500 บาทค่ะ" || got.AnswerModel != "gemini-test" ||
		len(got.Reply.Rooms) != 0 || got.Reason != port.ReasonNone {
		t.Errorf("answer: %+v", got)
	}
	// Gemini is given only the room asked about, and the owner's own words.
	if len(f.answerer.asked.Rooms) != 1 || f.answerer.asked.Rooms[0].Number != "205" || len(f.answerer.asked.Customs) != 1 || f.answerer.asked.Business != "หอสุขใจ" {
		t.Errorf("asked Gemini %+v", f.answerer.asked)
	}
	// A message the AI wasn't sure of goes to Gemini too, which decides.
	got, _ = respond("เอ่อ", port.Understanding{Route: pick("room_search", 0.4)})
	if got.Path != port.PathAnswer || got.Reason != port.ReasonUnsure {
		t.Errorf("unsure: %+v", got)
	}

	// Gemini declines, doesn't know, or makes a figure up.
	f.answerer.got = port.Answer{OffTopic: true}
	if got, _ = respond("ซื้อหุ้น", port.Understanding{Route: pick("rental_question", 0.9)}); got.Path != port.PathOffTopic {
		t.Errorf("Gemini says off topic: %+v", got)
	}
	f.answerer.got = port.Answer{Answerable: false, Text: "ไม่มีข้อมูล"}
	if got, _ = respond("ค่าไฟเท่าไหร่", port.Understanding{Route: pick("rental_question", 0.9)}); got.Path != port.PathHandoff ||
		got.Reason != port.ReasonNoAnswer || got.Reply.Text != entity.DefaultSettings(f.a).HandoffText {
		t.Errorf("no answer: %+v", got)
	}
	f.answerer.got = port.Answer{Answerable: true, Text: "ห้อง 205 ค่าเช่า 7,900 บาทค่ะ"}
	if got, _ = respond("ห้อง 205 ค่าเช่าเท่าไหร่", port.Understanding{Route: pick("rental_question", 0.9)}); got.Path != port.PathHandoff || got.Reason != port.ReasonMadeUp {
		t.Errorf("a made-up price must not be sent: %+v", got)
	}
	f.answerer.err = errors.New("down")
	if got, _ = respond("ถามอะไรสักอย่าง", port.Understanding{Route: pick("rental_question", 0.9)}); got.Path != port.PathHandoff || got.Reason != port.ReasonAnswerFails {
		t.Errorf("Gemini down: %+v", got)
	}

}

func TestRespondWithoutAI(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.rooms.listed = []port.RoomInfo{studio}
	tx := database.NewTxManager(f.db)
	repo := chatbotpg.NewRepository(f.db)

	// Without Gemini, searching and the owner's replies still work, and the rest goes to a person.
	noGemini := service.New(repo, f.rooms, tx, f.understander, "jev", nil)
	if caps := noGemini.Capabilities(); caps.Understander != "jev" || caps.Answerer {
		t.Errorf("capabilities: %+v", caps)
	}
	f.understander.got = port.Understanding{Route: pick("rental_question", 0.9)}
	got, err := noGemini.Respond(ctx, f.a, "หอสุขใจ", "ค่าไฟเท่าไหร่", nil)
	if err != nil || got.Path != port.PathHandoff || got.Reason != port.ReasonNoAnswerer {
		t.Errorf("no Gemini: %+v %v", got, err)
	}
	f.understander.got = port.Understanding{Route: pick("room_search", 0.9)}
	if got, err = noGemini.Respond(ctx, f.a, "หอสุขใจ", "มีห้องว่างไหม", nil); err != nil || got.Path != port.PathSearch || len(got.Reply.Rooms) != 1 {
		t.Errorf("search without Gemini: %+v %v", got, err)
	}

	// Without the AI that reads messages there's nothing to go on.
	blind := service.New(repo, f.rooms, tx, nil, "", nil)
	_, err = blind.Respond(ctx, f.a, "หอสุขใจ", "มีห้องว่างไหม", nil)
	wantKind(t, err, apperr.KindValidation)

	// A message that can't be read, or can't be sent.
	f.understander.err = errors.New("down")
	_, err = f.svc.Respond(ctx, f.a, "หอสุขใจ", "มีห้องว่างไหม", nil)
	wantKind(t, err, apperr.KindValidation)
	f.understander.err = nil
	for _, bad := range []string{"  ", strings.Repeat("ก", entity.MaxMessageText+1)} {
		_, err = f.svc.Respond(ctx, f.a, "หอสุขใจ", bad, nil)
		wantKind(t, err, apperr.KindValidation)
	}

	// Another workspace's custom replies are never offered.
	if _, err := f.svc.CreateIntent(ctx, f.b, reply("ของ B")); err != nil {
		t.Fatal(err)
	}
	f.understander.got = port.Understanding{Route: pick("greeting", 0.9)}
	if _, err := f.svc.Respond(ctx, f.a, "A", "สวัสดี", nil); err != nil || len(f.understander.asked.Customs) != 0 {
		t.Errorf("A was offered %d custom replies of B's (%v)", len(f.understander.asked.Customs), err)
	}
}

func TestRespondRemembersTheConversation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.rooms.listed = []port.RoomInfo{studio, penthouse, asok, taken}
	history := []port.Turn{
		{FromTenant: true, Text: "คอนโดที่สาทรยังว่างอยู่มั้ย"},
		{Text: "ห้อง 3001 (สาทร สกาย · เพนต์เฮาส์ · 85,000 บาท) ยังว่างอยู่ค่ะ สนใจนัดชมห้องไหมคะ"},
	}

	// The AI is shown the conversation, to read a short reply by.
	f.understander.got = port.Understanding{Route: pick("rental_question", 0.9)}
	f.answerer.got = port.Answer{Answerable: true, Text: "ได้เลยค่ะ วันไหนสะดวกคะ"}
	if _, err := f.svc.Respond(ctx, f.a, "หอสุขใจ", "ได้เลย", history); err != nil {
		t.Fatal(err)
	}
	if len(f.understander.asked.History) != 2 || len(f.answerer.asked.History) != 2 {
		t.Errorf("history not passed on: %+v %+v", f.understander.asked.History, f.answerer.asked.History)
	}

	// "ห้องนั้น" is the room last talked about, and a project not named again is the one before.
	f.understander.got = port.Understanding{Route: pick("room_search", 0.9)}
	got, err := f.svc.Respond(ctx, f.a, "หอสุขใจ", "ห้องนั้นยังว่างอยู่ไหม", history)
	if err != nil || got.Path != port.PathSearch || len(got.Filters.RoomNumbers) != 1 || got.Filters.RoomNumbers[0] != "3001" {
		t.Errorf("that room: %+v %v", got, err)
	}
	got, err = f.svc.Respond(ctx, f.a, "หอสุขใจ", "มีห้องว่างอีกไหม", history)
	if err != nil || got.Filters.Project != "สาทร สกาย" {
		t.Errorf("the project: %+v %v", got.Filters, err)
	}
	// Without history, nothing is carried.
	got, _ = f.svc.Respond(ctx, f.a, "หอสุขใจ", "มีห้องว่างอีกไหม", nil)
	if got.Filters.Project != "" {
		t.Errorf("nothing to remember: %+v", got.Filters)
	}

	// Only the latest turns are kept.
	var long []port.Turn
	for range 30 {
		long = append(long, port.Turn{FromTenant: true, Text: "ก"})
	}
	if _, err := f.svc.Respond(ctx, f.a, "หอสุขใจ", "ข", long); err != nil || len(f.understander.asked.History) != port.MaxHistory {
		t.Errorf("kept %d turns: %v", len(f.understander.asked.History), err)
	}
}

func (a *answerer) Translate(_ context.Context, reply, _ string) (string, error) {
	return "[en] " + reply, a.err
}

func TestRespondToTheOtherCases(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	lat, lng := 13.72, 100.53
	sathorn := studio
	sathorn.Address, sathorn.Latitude, sathorn.Longitude = "ถนนสาทรใต้", &lat, &lng
	sathorn.Photos = []string{"https://x/1.jpg", "https://x/2.jpg"}
	f.rooms.listed = []port.RoomInfo{sathorn, penthouse, asok, taken}
	f.answerer.got = port.Answer{Answerable: true, Text: "ค่าไฟหน่วยละ 8 บาทค่ะ สนใจนัดชมวันไหนดีคะ"}
	respond := func(message string, u port.Understanding, history ...port.Turn) *port.Outcome {
		t.Helper()
		f.understander.got = u
		got, err := f.svc.Respond(ctx, f.a, "หอสุขใจ", message, history)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	route := func(r string) port.Understanding { return port.Understanding{Route: pick(r, 0.9)} }

	// Ending the chat is thanked for, without a push.
	if got := respond("ไม่เป็นไรค่ะ ขอบคุณ", route("goodbye")); got.Path != port.PathGoodbye || !strings.HasPrefix(got.Reply.Text, "ยินดีให้บริการค่ะ คุณลูกค้า") {
		t.Errorf("goodbye: %+v", got)
	}
	// Haggling and asking for a person go to a person.
	if got := respond("ลดได้ไหม", route("negotiate")); got.Path != port.PathHandoff || got.Reason != port.ReasonNegotiate {
		t.Errorf("negotiate: %+v", got)
	}
	if got := respond("ขอคุยกับแอดมิน", route("ask_person")); got.Path != port.PathHandoff || got.Reason != port.ReasonAskedPerson {
		t.Errorf("ask person: %+v", got)
	}
	// Where a project is: with a pin, or which project when it's not said.
	if got := respond("สาทร สกายอยู่ตรงไหน", port.Understanding{Route: pick("location", 0.9), Project: pick("สาทร สกาย", 0.9)}); got.Path != port.PathLocation ||
		got.Reply.Location == nil || got.Reply.Location.Latitude != lat || !strings.Contains(got.Reply.Text, "ถนนสาทรใต้") {
		t.Errorf("location: %+v", got.Reply)
	}
	if got := respond("อยู่ตรงไหน", route("location")); len(got.Reply.QuickReplies) != 2 || got.Reply.Location != nil {
		t.Errorf("which project: %+v", got.Reply)
	}
	if got := respond("อโศก การ์เด้นอยู่ไหน", port.Understanding{Route: pick("location", 0.9), Project: pick("อโศก การ์เด้น", 0.9)}); got.Path != port.PathHandoff || got.Reason != port.ReasonNoLocation {
		t.Errorf("no location: %+v", got)
	}
	// A room's photos; without a room, its cards.
	if got := respond("ขอรูปห้อง 205 เพิ่ม", route("photos")); got.Path != port.PathPhotos || len(got.Reply.Photos) != 2 {
		t.Errorf("photos: %+v", got.Reply)
	}
	if got := respond("ขอรูปห้อง 3001", route("photos")); got.Path != port.PathHandoff || got.Reason != port.ReasonNoPhotos {
		t.Errorf("no photos: %+v", got)
	}
	if got := respond("ขอรูปหน่อย", route("photos")); got.Path != port.PathSearch {
		t.Errorf("photos of no room: %+v", got)
	}
	// A room question that asks something else too: the rooms, then Gemini on the rest.
	got := respond("205 ว่างไหม ค่าไฟเท่าไหร่", port.Understanding{Route: pick("room_search", 0.9), Also: pick("yes", 0.9)})
	if got.Path != port.PathSearch || len(got.Reply.Rooms) != 1 || !strings.HasSuffix(got.Reply.Text, "\nค่าไฟหน่วยละ 8 บาทค่ะ สนใจนัดชมวันไหนดีคะ") ||
		strings.Contains(got.Reply.Text, "สนใจนัดชมห้องไหมคะ") || !strings.Contains(f.answerer.asked.Shown, "ห้อง 205") {
		t.Errorf("also: %q", got.Reply.Text)
	}
	// Moving in later counts rooms that free up by then.
	if got := respond("จะเข้าอยู่ ม.ค. มีสตูดิโอที่อโศกไหม", port.Understanding{Route: pick("room_search", 0.9), Project: pick("อโศก การ์เด้น", 0.9)}); got.Filters.MoveIn == nil {
		t.Errorf("move in: %+v", got.Filters)
	}
	// Written in English, the reply is translated; Gemini answers in English itself.
	if got := respond("is room 205 available?", route("room_search")); !strings.HasPrefix(got.Reply.Text, "[en] ") {
		t.Errorf("english: %q", got.Reply.Text)
	}
	if got := respond("how much is the deposit?", route("rental_question")); strings.HasPrefix(got.Reply.Text, "[en] ") {
		t.Errorf("Gemini's answer shouldn't be translated: %q", got.Reply.Text)
	}
}
