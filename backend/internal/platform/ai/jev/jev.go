// Package jev is a client for TypeSafe's Jev model
// (https://docs.typesafe.ai/api), which picks one of the given choices and
// says how likely each is.
package jev

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.typesafe.ai"
	DefaultModel   = "jev-latest"

	attempts = 3
)

type Config struct {
	APIKey  string
	Model   string // DefaultModel when empty
	BaseURL string // DefaultBaseURL when empty
}

type Client struct {
	cfg   Config
	http  *http.Client
	sleep func(context.Context, time.Duration) error
}

func New(cfg Config) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("jev: an API key is required")
	}
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}, sleep: sleep}, nil
}

// Question is one multiple-choice question about the text.
type Question struct {
	Name         string            // how the answer is looked up; unique in a request
	Instructions string            // what to decide
	Criteria     map[string]string // each choice's name and what it means
}

// AskRequest puts several questions about one text in a single call. The
// questions are answered independently, and cost no more time than one.
type AskRequest struct {
	State     string // the text the questions are about
	Questions []Question
}

type Answer struct {
	Choice        string // one of the question's criteria names
	Confidence    float64
	Probabilities map[string]float64
}

type Result struct {
	Answers      map[string]Answer // by question name
	Model        string            // the model that answered
	InputTokens  int
	OutputTokens int
}

type request struct {
	Model     string              `json:"model"`
	State     string              `json:"state"`
	Questions map[string]question `json:"questions"`
}

type question struct {
	Type         string            `json:"type"`
	Instructions string            `json:"instructions"`
	Criteria     map[string]string `json:"criteria"`
}

type response struct {
	Model   string `json:"model"`
	Answers map[string]struct {
		Choice        string             `json:"choice"`
		Confidence    float64            `json:"confidence"`
		Probabilities map[string]float64 `json:"probabilities"`
	} `json:"answers"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

func (c *Client) Ask(ctx context.Context, req AskRequest) (Result, error) {
	if len(req.Questions) == 0 {
		return Result{}, errors.New("jev: no questions")
	}
	asked := make(map[string]question, len(req.Questions))
	for _, q := range req.Questions {
		if _, dup := asked[q.Name]; dup || q.Name == "" || len(q.Criteria) == 0 {
			return Result{}, fmt.Errorf("jev: question %q needs a unique name and choices", q.Name)
		}
		asked[q.Name] = question{Type: "choice", Instructions: q.Instructions, Criteria: q.Criteria}
	}
	body, err := json.Marshal(request{Model: c.cfg.Model, State: req.State, Questions: asked})
	if err != nil {
		return Result{}, fmt.Errorf("jev: %w", err)
	}

	var out response
	if err := c.post(ctx, body, &out); err != nil {
		return Result{}, err
	}
	result := Result{Answers: map[string]Answer{}, Model: out.Model, InputTokens: out.Usage.InputTokens, OutputTokens: out.Usage.OutputTokens}
	for _, q := range req.Questions {
		a, ok := out.Answers[q.Name]
		if _, known := q.Criteria[a.Choice]; !ok || !known {
			return Result{}, fmt.Errorf("jev: unusable answer %q to %q", a.Choice, q.Name)
		}
		result.Answers[q.Name] = Answer{Choice: a.Choice, Confidence: a.Confidence, Probabilities: a.Probabilities}
	}
	return result, nil
}

// post sends one request, waiting and trying again when the API is busy
// (429 rate limit, 529 overloaded).
func (c *Client) post(ctx context.Context, body []byte, out any) error {
	for attempt := 1; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.cfg.BaseURL, "/")+"/v1/systemone", bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("jev: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
		req.Header.Set("Content-Type", "application/json")
		res, err := c.http.Do(req)
		if err != nil {
			return fmt.Errorf("jev: %w", err)
		}
		data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		res.Body.Close()
		if err != nil {
			return fmt.Errorf("jev: read response: %w", err)
		}

		busy := res.StatusCode == http.StatusTooManyRequests || res.StatusCode == 529
		switch {
		case res.StatusCode == http.StatusOK:
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("jev: decode response: %w", err)
			}
			return nil
		case busy && attempt < attempts:
			wait := time.Duration(attempt) * time.Second
			if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && s >= 0 {
				wait = time.Duration(s) * time.Second
			}
			if err := c.sleep(ctx, wait); err != nil {
				return fmt.Errorf("jev: %w", err)
			}
		default:
			return fmt.Errorf("jev: status %d: %.300s", res.StatusCode, data)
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
