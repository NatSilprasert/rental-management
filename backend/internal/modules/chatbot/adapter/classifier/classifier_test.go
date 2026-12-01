package classifier

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/platform/ai/gemini"
	"rental-management/backend/internal/platform/ai/jev"
)

var intents = []entity.Intent{{Key: "price", Description: "ถามราคา", Examples: []string{"เท่าไหร่"}}}

var want = entity.Classification{Intent: "price", Confidence: 0.8, Model: "m", InputTokens: 10, OutputTokens: 2}

type fakeJev struct {
	asked jev.ChoiceRequest
	err   error
}

func (f *fakeJev) Choose(_ context.Context, req jev.ChoiceRequest) (jev.Choice, error) {
	f.asked = req
	return jev.Choice{Choice: "price", Confidence: 0.8, Model: "m", InputTokens: 10, OutputTokens: 2}, f.err
}

type fakeGemini struct {
	asked gemini.ChoiceRequest
	err   error
}

func (f *fakeGemini) Choose(_ context.Context, req gemini.ChoiceRequest) (gemini.Choice, error) {
	f.asked = req
	return gemini.Choice{Choice: "price", Confidence: 0.8, Model: "m", InputTokens: 10, OutputTokens: 2}, f.err
}

func TestJev(t *testing.T) {
	client := &fakeJev{}
	got, err := NewJev(client).Classify(context.Background(), "ห้องเท่าไหร่", intents)
	if err != nil || got != want {
		t.Fatalf("%+v %v", got, err)
	}
	// Every intent is offered with its examples, and so is "none of these".
	c := client.asked.Criteria
	if client.asked.State != "ห้องเท่าไหร่" || len(c) != 2 || !strings.Contains(c["price"], "เท่าไหร่") || c[entity.OtherIntent] == "" {
		t.Errorf("asked %+v", client.asked)
	}

	client.err = errors.New("down")
	if got, err := NewJev(client).Classify(context.Background(), "x", intents); err == nil || got != (entity.Classification{}) {
		t.Errorf("%+v %v", got, err)
	}
}

func TestGemini(t *testing.T) {
	client := &fakeGemini{}
	got, err := NewGemini(client).Classify(context.Background(), "ห้องเท่าไหร่", intents)
	if err != nil || got != want {
		t.Fatalf("%+v %v", got, err)
	}
	asked := client.asked
	if asked.Input != "ห้องเท่าไหร่" || !slices.Equal(asked.Choices, []string{"price", entity.OtherIntent}) ||
		!strings.Contains(asked.Instructions, "- price: ถามราคา ตัวอย่าง: เท่าไหร่") || strings.Contains(asked.Instructions, "ห้องเท่าไหร่") {
		t.Errorf("asked %+v", asked)
	}

	client.err = errors.New("down")
	if got, err := NewGemini(client).Classify(context.Background(), "x", intents); err == nil || got != (entity.Classification{}) {
		t.Errorf("%+v %v", got, err)
	}
}
