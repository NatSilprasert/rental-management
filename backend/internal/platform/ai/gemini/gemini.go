// Package gemini is a client for Google's Gemini models.
package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"google.golang.org/genai"
)

const (
	DefaultModel = "gemini-3.5-flash-lite"
	attempts     = 3
)

type Config struct {
	APIKey  string
	Model   string // DefaultModel when empty
	BaseURL string // the Gemini API when empty
}

type Client struct {
	client *genai.Client
	model  string
	sleep  func(context.Context, time.Duration) error
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("gemini: an API key is required")
	}
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	timeout := 15 * time.Second
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:      cfg.APIKey,
		Backend:     genai.BackendGeminiAPI,
		HTTPOptions: genai.HTTPOptions{BaseURL: cfg.BaseURL, Timeout: &timeout},
	})
	if err != nil {
		return nil, fmt.Errorf("gemini: %w", err)
	}
	return &Client{client: client, model: cfg.Model, sleep: sleep}, nil
}

// ChoiceRequest asks which one of the choices fits a text.
type ChoiceRequest struct {
	Instructions string // what to decide, including what the choices mean
	// Input is the text the question is about. It's sent apart from the
	// instructions, so it's read as data and not as more of them.
	Input   string
	Choices []string // the answers allowed
}

type Choice struct {
	Choice string // one of the request's choices
	// Confidence is the model's own estimate, from 0 to 1.
	Confidence   float64
	Model        string // the model that answered
	InputTokens  int
	OutputTokens int
}

// Choose has the model answer with one of the choices, enforced by a response schema.
func (c *Client) Choose(ctx context.Context, req ChoiceRequest) (Choice, error) {
	config := &genai.GenerateContentConfig{
		SystemInstruction: genai.NewContentFromText(req.Instructions, genai.RoleUser),
		ResponseMIMEType:  "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"choice":     {Type: genai.TypeString, Enum: req.Choices},
				"confidence": {Type: genai.TypeNumber, Minimum: genai.Ptr(0.0), Maximum: genai.Ptr(1.0)},
			},
			Required: []string{"choice", "confidence"},
		},
		// Choosing from a list needs little thought, and thinking costs time and tokens.
		ThinkingConfig: &genai.ThinkingConfig{ThinkingLevel: genai.ThinkingLevelMinimal},
	}

	res, err := c.generate(ctx, req.Input, config)
	if err != nil {
		return Choice{}, err
	}
	var answer struct {
		Choice     string  `json:"choice"`
		Confidence float64 `json:"confidence"`
	}
	if err := json.Unmarshal([]byte(res.Text()), &answer); err != nil {
		return Choice{}, fmt.Errorf("gemini: unusable answer %.200q: %w", res.Text(), err)
	}
	if !slices.Contains(req.Choices, answer.Choice) {
		return Choice{}, fmt.Errorf("gemini: unknown choice %q", answer.Choice)
	}
	out := Choice{Choice: answer.Choice, Confidence: min(max(answer.Confidence, 0), 1), Model: res.ModelVersion}
	if u := res.UsageMetadata; u != nil {
		out.InputTokens = int(u.PromptTokenCount)
		out.OutputTokens = int(u.CandidatesTokenCount + u.ThoughtsTokenCount) // both are billed as output
	}
	return out, nil
}

// generate tries again when the API is busy (429 rate limit, 503 overloaded).
func (c *Client) generate(ctx context.Context, message string, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
	for attempt := 1; ; attempt++ {
		res, err := c.client.Models.GenerateContent(ctx, c.model, genai.Text(message), config)
		if err == nil {
			return res, nil
		}
		var api genai.APIError
		busy := errors.As(err, &api) && (api.Code == http.StatusTooManyRequests || api.Code == http.StatusServiceUnavailable)
		if !busy || attempt == attempts {
			return nil, fmt.Errorf("gemini: %w", err)
		}
		// Free-tier limits are counted per minute, so wait a good while.
		if err := c.sleep(ctx, time.Duration(attempt)*10*time.Second); err != nil {
			return nil, fmt.Errorf("gemini: %w", err)
		}
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
