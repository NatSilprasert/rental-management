package understander

import (
	"context"

	"rental-management/backend/internal/modules/chatbot/port"
	"rental-management/backend/internal/platform/ai/jev"
)

type jevClient interface {
	Ask(ctx context.Context, req jev.AskRequest) (jev.Result, error)
}

// Jev asks every question in one request.
type Jev struct{ client jevClient }

var _ port.Understander = (*Jev)(nil)

func NewJev(client jevClient) *Jev { return &Jev{client: client} }

func (j *Jev) Understand(ctx context.Context, in port.UnderstandInput) (port.Understanding, error) {
	var questions []jev.Question
	for _, q := range questionsFor(in) {
		criteria := map[string]string{}
		for _, o := range q.Options {
			criteria[o.Key] = o.Description
		}
		questions = append(questions, jev.Question{Name: q.Name, Instructions: q.Instructions, Criteria: criteria})
	}
	got, err := j.client.Ask(ctx, jev.AskRequest{State: statement(in), Questions: questions})
	if err != nil {
		return port.Understanding{}, err
	}
	answers := map[string]choice{}
	for name, a := range got.Answers {
		answers[name] = choice{Key: a.Choice, Confidence: a.Confidence}
	}
	u := assemble(in, answers)
	u.Model, u.InputTokens, u.OutputTokens = got.Model, got.InputTokens, got.OutputTokens
	return u, nil
}
