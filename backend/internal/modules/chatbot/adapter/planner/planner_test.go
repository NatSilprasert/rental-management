package planner

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
	"rental-management/backend/internal/platform/ai/gemini"
)

type fake struct {
	asked gemini.Request
	json  string
	err   error
}

func (f *fake) Generate(_ context.Context, req gemini.Request) (gemini.Output, error) {
	f.asked = req
	return gemini.Output{JSON: f.json, Model: "gemini-test", InputTokens: 2100, OutputTokens: 60}, f.err
}

func ptr[T any](v T) *T { return &v }

var input = port.PlanInput{
	Message:   "ห้องนั้นว่างไหม",
	History:   []port.Turn{{FromTenant: true, Text: "สาทรมีห้องไหม"}, {Text: "ห้อง 205 ยังว่างค่ะ"}},
	Business:  "หอสุขใจ",
	Knowledge: "ค่าไฟหน่วยละ 8 บาท",
	Customs:   []entity.Intent{{Key: "reply_a", IntentDetails: entity.IntentDetails{Question: "ถามเรื่องเลี้ยงสัตว์ เช่น เลี้ยงแมวได้ไหม", ReplyText: "ได้ค่ะ"}}},
	Properties: []port.Property{{Name: "สาทร สกาย", Address: "ถนนสาทรใต้", Kinds: []string{"studio"}, Free: 1, Total: 2,
		RentLow: ptr[int64](850000), RentHigh: ptr[int64](900000), Rooms: []string{"205", "206"}}},
	Settings: entity.DefaultSettings(uuid.New()),
	Today:    time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC),
}

func TestPlan(t *testing.T) {
	client := &fake{json: `{"action":"rooms","property":"สาทร สกาย","rooms":["a202"," 205 ","205"],"bedrooms":1,"rent_max":12000,
		"rent_about":0,"floor_min":20,"floor_max":29,"move_in":"2027-01-01","lang":"th","text":" "}`}
	plan, err := New(client).Plan(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	f := plan.Filters
	if plan.Action != port.ActionRooms || f.Property != "สาทร สกาย" || strings.Join(f.RoomNumbers, ",") != "A202,205" || *f.Bedrooms != 1 ||
		*f.RentMax != 1200000 || f.RentAbout != nil || *f.FloorMin != 20 || f.MoveIn.Format(time.DateOnly) != "2027-01-01" || plan.Text != "" ||
		plan.Model != "gemini-test" || plan.InputTokens != 2100 {
		t.Errorf("plan: %+v %+v", plan, f)
	}
	// The chat comes as the input, apart from the instructions.
	if !strings.Contains(client.asked.Input, "ลูกค้า: สาทรมีห้องไหม\nบอท: ห้อง 205 ยังว่างค่ะ") || !strings.HasSuffix(client.asked.Input, "ข้อความล่าสุดของลูกค้า: ห้องนั้นว่างไหม") {
		t.Errorf("input: %q", client.asked.Input)
	}
	// The instructions hold the rules, the character, the properties, the owner's words and today; no room's details.
	for _, want := range []string{"action (เลือกหนึ่งอย่าง)", "อลิส", "สาทร สกาย | ถนนสาทรใต้ | สตูดิโอ | 1/2 | 8500-9000 | - | 205, 206", "ค่าไฟหน่วยละ 8 บาท",
		"reply_a: ถามเรื่องเลี้ยงสัตว์ เช่น เลี้ยงแมวได้ไหม => ได้ค่ะ", "วันนี้: 2026-12-02"} {
		if !strings.Contains(client.asked.Instructions, want) {
			t.Errorf("instructions lack %q", want)
		}
	}
	if strings.Contains(client.asked.Instructions, "ข้อมูลห้องที่ขอ (JSON)") {
		t.Error("no room's details on the first round")
	}
	// Properties and replies can only be ones that exist.
	schema, _ := json.Marshal(client.asked.Schema)
	for _, want := range []string{`"property":{"enum":["สาทร สกาย"]`, `"custom":{"enum":["reply_a"]`, `"required":["action","lang","text"]`} {
		if !strings.Contains(string(schema), want) {
			t.Errorf("schema lacks %s: %s", want, schema)
		}
	}
}

func TestPlanWithDetails(t *testing.T) {
	client := &fake{json: `{"action":"reply","lang":"en","text":"Room 205 rents for 8,500 THB."}`}
	in := input
	in.Details = []port.RoomInfo{{PropertyName: "สาทร สกาย", Number: "205", Type: "studio", Status: "available", Rent: ptr[int64](850000), Deposit: ptr[int64](1700000)}}
	plan, err := New(client).Plan(context.Background(), in)
	if err != nil || plan.Lang != "en" || plan.Action != port.ActionReply {
		t.Fatalf("%+v %v", plan, err)
	}
	if !strings.Contains(client.asked.Instructions, `"room":"205","type":"สตูดิโอ","status":"ว่าง","rent":8500,"deposit":17000`) {
		t.Errorf("details: %s", client.asked.Instructions)
	}
}

func TestPlanRejects(t *testing.T) {
	for _, raw := range []string{`not json`, `{"action":"dance","lang":"th","text":""}`} {
		if _, err := New(&fake{json: raw}).Plan(context.Background(), input); err == nil {
			t.Errorf("%s should fail", raw)
		}
	}
	// A property that doesn't exist is dropped; the language defaults to Thai.
	plan, err := New(&fake{json: `{"action":"rooms","property":"ไม่มี","text":""}`}).Plan(context.Background(), input)
	if err != nil || plan.Filters.Property != "" || plan.Lang != "th" {
		t.Errorf("%+v %v", plan, err)
	}
	if _, err := New(&fake{err: errors.New("down")}).Plan(context.Background(), input); err == nil {
		t.Error("an AI failure should come back as one")
	}
}

func TestTranslate(t *testing.T) {
	client := &fake{json: `{"text":" Yes, cats are welcome, {name} "}`}
	got, err := New(client).Translate(context.Background(), "เลี้ยงแมวได้ค่ะ {name}", "en")
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "Yes, cats are welcome, {name}" || got.InputTokens != 2100 || got.OutputTokens != 60 {
		t.Errorf("translation: %+v", got)
	}
	// Only the text is sent as the input, and the language is named in the instructions.
	if client.asked.Input != "เลี้ยงแมวได้ค่ะ {name}" || !strings.Contains(client.asked.Instructions, "ภาษาอังกฤษ") || !strings.Contains(client.asked.Instructions, "{name}") {
		t.Errorf("asked %+v", client.asked)
	}
	if _, err := New(&fake{json: "nope"}).Translate(context.Background(), "x", "en"); err == nil {
		t.Error("unusable answer was accepted")
	}
	if _, err := New(&fake{err: errors.New("down")}).Translate(context.Background(), "x", "en"); err == nil {
		t.Error("an error was swallowed")
	}
	// A language with no name is given by its code.
	client = &fake{json: `{"text":"x"}`}
	if _, err := New(client).Translate(context.Background(), "x", "ja"); err != nil || !strings.Contains(client.asked.Instructions, "ja") {
		t.Errorf("code: %v %q", err, client.asked.Instructions)
	}
}
