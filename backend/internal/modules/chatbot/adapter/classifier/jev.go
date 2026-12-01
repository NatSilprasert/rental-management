// Package classifier implements port.Classifier with the AI clients in
// platform/ai: it words the question about a tenant's message for each model.
package classifier

import (
	"context"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
	"rental-management/backend/internal/platform/ai/jev"
)

const jevInstructions = "ผู้เช่าหรือผู้สนใจเช่าห้องส่งข้อความนี้มาทางแชต ข้อความต้องการเรื่องอะไร"

type jevClient interface {
	Choose(ctx context.Context, req jev.ChoiceRequest) (jev.Choice, error)
}

// Jev is the main classifier.
type Jev struct{ client jevClient }

var _ port.Classifier = (*Jev)(nil)

func NewJev(client jevClient) *Jev { return &Jev{client: client} }

func (j *Jev) Classify(ctx context.Context, message string, intents []entity.Intent) (entity.Classification, error) {
	criteria := map[string]string{}
	for _, i := range entity.WithOther(intents) {
		criteria[i.Key] = i.Criteria()
	}
	got, err := j.client.Choose(ctx, jev.ChoiceRequest{State: message, Instructions: jevInstructions, Criteria: criteria})
	if err != nil {
		return entity.Classification{}, err
	}
	return entity.Classification{
		Intent: got.Choice, Confidence: got.Confidence, Model: got.Model,
		InputTokens: got.InputTokens, OutputTokens: got.OutputTokens,
	}, nil
}
