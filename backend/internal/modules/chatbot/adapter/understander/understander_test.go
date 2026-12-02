package understander

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
	"rental-management/backend/internal/platform/ai/gemini"
	"rental-management/backend/internal/platform/ai/jev"
)

var (
	asok    = port.RoomInfo{ID: uuid.New(), ProjectName: "อโศก การ์เด้น", Address: "อโศก", Number: "2108", Type: "two_bedroom", Status: "available", Rent: ptr[int64](3800000)}
	sathon  = port.RoomInfo{ID: uuid.New(), ProjectName: "สาทร สกาย", Address: "สาทรเหนือ", Number: "205", Type: "studio", Status: "available", Rent: ptr[int64](850000)}
	sathon2 = port.RoomInfo{ID: uuid.New(), ProjectName: "สาทร สกาย", Number: "301", Type: "studio", Status: "occupied"}
	sathon3 = port.RoomInfo{ID: uuid.New(), ProjectName: "สาทร สกาย", Number: "302", Type: "studio", Status: "available"}
)

func ptr[T any](v T) *T { return &v }

var input = port.UnderstandInput{
	Message: "มีสตูดิโอที่สาทรสกายว่างไหม",
	Customs: []entity.Intent{
		{Key: "reply_a", IntentDetails: entity.IntentDetails{Name: "สัตว์เลี้ยง", Examples: []string{"เลี้ยงแมวได้ไหม"}}},
	},
	// Projects p1 (อโศก การ์เด้น) and p2 (สาทร สกาย).
	Rooms: []port.RoomInfo{asok, sathon, sathon2, sathon3},
}

func names(qs []question) []string {
	var out []string
	for _, q := range qs {
		out = append(out, q.Name)
	}
	return out
}

func TestQuestions(t *testing.T) {
	qs := questionsFor(input)
	if got := names(qs); !slices.Equal(got, []string{"custom", "route", "also", "project"}) {
		t.Fatalf("questions: %v", got)
	}
	// Every question ends with a way to say "none of these", and the custom
	// reply is offered with its name and examples.
	if qs[0].Options[0].Key != "reply_a" || qs[0].Options[1].Key != noCustom ||
		qs[0].Options[0].Description != "สัตว์เลี้ยง ตัวอย่าง: เลี้ยงแมวได้ไหม" {
		t.Errorf("custom: %+v", qs[0].Options)
	}
	// Each project is offered with what's known of it.
	var keys []string
	for _, o := range qs[3].Options {
		keys = append(keys, o.Key)
	}
	if !slices.Equal(keys, []string{"p1", "p2", noProject}) {
		t.Errorf("project options: %v", keys)
	}
	for _, want := range []string{"สาทร สกาย", "สาทรเหนือ", "มี สตูดิโอ", "ห้องว่าง 2 ห้อง", "ค่าเช่า 8500-8500 บาท"} {
		if !strings.Contains(qs[3].Options[1].Description, want) {
			t.Errorf("project description %q lacks %q", qs[3].Options[1].Description, want)
		}
	}

	// With nothing to choose from, a question is left out.
	if got := names(questionsFor(port.UnderstandInput{Message: "x"})); !slices.Equal(got, []string{"route", "also"}) {
		t.Errorf("bare: %v", got)
	}
}

var picks = map[string]choice{
	"custom": {"none", 1}, "route": {"room_search", 0.8}, "project": {"p2", 0.9},
}

func TestAssemble(t *testing.T) {
	u := assemble(input, picks)
	want := port.Understanding{Route: port.Pick{Value: "room_search", Confidence: 0.8}, Project: port.Pick{Value: "สาทร สกาย", Confidence: 0.9}}
	if u != want {
		t.Errorf("got %+v", u)
	}
	none := assemble(input, map[string]choice{"custom": {"reply_a", 1}, "route": {"off_topic", 1}, "project": {noProject, 1}})
	if none.Custom.Value != "reply_a" || none.Project.Value != "" {
		t.Errorf("none of these: %+v", none)
	}
}

type fakeJev struct {
	asked jev.AskRequest
	err   error
}

func (f *fakeJev) Ask(_ context.Context, req jev.AskRequest) (jev.Result, error) {
	f.asked = req
	answers := map[string]jev.Answer{}
	for name, c := range picks {
		answers[name] = jev.Answer{Choice: c.Key, Confidence: c.Confidence}
	}
	return jev.Result{Answers: answers, Model: "jev-test", InputTokens: 900, OutputTokens: 10}, f.err
}

func TestJev(t *testing.T) {
	client := &fakeJev{}
	u, err := NewJev(client).Understand(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if u.Project.Value != "สาทร สกาย" || u.Model != "jev-test" || u.InputTokens != 900 {
		t.Errorf("got %+v", u)
	}
	// One request holds every question, with the message as its subject.
	if client.asked.State != input.Message || len(client.asked.Questions) != 4 ||
		client.asked.Questions[1].Criteria["off_topic"] == "" {
		t.Errorf("asked %+v", client.asked)
	}
	client.err = errors.New("down")
	if _, err := NewJev(client).Understand(context.Background(), input); err == nil {
		t.Error("an AI failure should come back as one")
	}
}

type fakeGemini struct {
	asked gemini.Request
	json  string
	err   error
}

func (f *fakeGemini) Generate(_ context.Context, req gemini.Request) (gemini.Output, error) {
	f.asked = req
	return gemini.Output{JSON: f.json, Model: "gemini-test"}, f.err
}

const geminiAnswer = `{"custom":"none","custom_confidence":1,"route":"room_search","route_confidence":0.8,
"also":"yes","also_confidence":0.9,"project":"p2","project_confidence":0.9}`

func TestGemini(t *testing.T) {
	client := &fakeGemini{json: geminiAnswer}
	u, err := NewGemini(client).Understand(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if u.Route.Value != "room_search" || u.Project != (port.Pick{Value: "สาทร สกาย", Confidence: 0.9}) || u.Also.Value != "yes" || u.Model != "gemini-test" {
		t.Errorf("got %+v", u)
	}
	if client.asked.Input != input.Message || client.asked.Thinking != gemini.ThinkingMinimal {
		t.Errorf("asked %+v", client.asked)
	}
	schema, _ := json.Marshal(client.asked.Schema)
	for _, want := range []string{`"route_confidence"`, `"enum":["greeting","goodbye","negotiate","ask_person","location","photos","room_search","rental_question","off_topic"]`, `"p1","p2","none"`} {
		if !strings.Contains(string(schema), want) {
			t.Errorf("schema lacks %s: %s", want, schema)
		}
	}

	for name, bad := range map[string]string{
		"not json":       `route`,
		"unknown choice": `{"custom":"none","custom_confidence":1,"route":"chat","route_confidence":1,"project":"p1","project_confidence":1}`,
		"missing answer": `{"route":"room_search","route_confidence":1}`,
	} {
		client.json = bad
		if _, err := NewGemini(client).Understand(context.Background(), input); err == nil {
			t.Errorf("%s should be refused", name)
		}
	}
	client.json, client.err = geminiAnswer, errors.New("down")
	if _, err := NewGemini(client).Understand(context.Background(), input); err == nil {
		t.Error("an AI failure should come back as one")
	}
}
