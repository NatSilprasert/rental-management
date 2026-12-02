// Package gemini is a client for Google's Gemini models.
package gemini

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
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

// Model is the model the client asks.
func (c *Client) Model() string { return c.model }

// Thinking is how much the model reasons before answering. More is slower and
// costs more tokens.
type Thinking string

const (
	ThinkingMinimal Thinking = "minimal" // enough for choosing from a list
	ThinkingLow     Thinking = "low"     // for answering from given facts
)

// Request asks for a JSON answer in the shape of a JSON Schema.
type Request struct {
	Instructions string // what to do and with what facts
	// Input is the text to work on. It's sent apart from the instructions, so
	// it's read as data and not as more of them.
	Input    string
	Schema   map[string]any // a JSON Schema the answer must follow
	Thinking Thinking       // ThinkingMinimal when empty
}

type Output struct {
	JSON         string // the answer, as JSON in the shape of the schema
	Model        string // the model that answered
	InputTokens  int
	OutputTokens int
}

func (c *Client) Generate(ctx context.Context, req Request) (Output, error) {
	level := genai.ThinkingLevelMinimal
	if req.Thinking == ThinkingLow {
		level = genai.ThinkingLevelLow
	}
	config := &genai.GenerateContentConfig{
		SystemInstruction:  genai.NewContentFromText(req.Instructions, genai.RoleUser),
		ResponseMIMEType:   "application/json",
		ResponseJsonSchema: req.Schema,
		ThinkingConfig:     &genai.ThinkingConfig{ThinkingLevel: level},
	}
	res, err := c.generate(ctx, req.Input, config)
	if err != nil {
		return Output{}, err
	}
	text := strings.TrimSpace(res.Text())
	if text == "" {
		return Output{}, errors.New("gemini: empty answer")
	}
	out := Output{JSON: text, Model: res.ModelVersion}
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
