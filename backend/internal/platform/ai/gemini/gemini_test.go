package gemini

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var ask = Request{
	Instructions: "เรื่องอะไร",
	Input:        "ห้องเท่าไหร่",
	Schema: map[string]any{
		"type":       "object",
		"properties": map[string]any{"route": map[string]any{"type": "string", "enum": []string{"price", "other"}}},
		"required":   []string{"route"},
	},
}

func serve(t *testing.T, replies ...func(http.ResponseWriter, *http.Request)) (*Client, *int) {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		replies[min(calls, len(replies))-1](w, r)
	}))
	t.Cleanup(srv.Close)
	c, err := New(context.Background(), Config{APIKey: "test-key", BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	c.sleep = func(context.Context, time.Duration) error { return nil }
	return c, &calls
}

func reply(status int, body string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

// answering is a response whose text is the model's JSON.
func answering(text string) string {
	quoted, _ := json.Marshal(text)
	return `{"candidates":[{"content":{"role":"model","parts":[{"text":` + string(quoted) + `}]}}],
"modelVersion":"gemini-3.5-flash-lite","usageMetadata":{"promptTokenCount":200,"candidatesTokenCount":15,"thoughtsTokenCount":5}}`
}

func TestGenerate(t *testing.T) {
	c, calls := serve(t,
		reply(429, `{"error":{"code":429,"message":"slow down","status":"RESOURCE_EXHAUSTED"}}`),
		func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			if !strings.HasSuffix(r.URL.Path, "models/gemini-3.5-flash-lite:generateContent") || r.Header.Get("x-goog-api-key") != "test-key" {
				t.Errorf("request: %s", r.URL.Path)
			}
			// The schema is enforced, the input travels apart, and thinking is kept low.
			for _, want := range []string{`"enum":["price","other"]`, `"thinkingLevel":"MINIMAL"`, `"responseMimeType":"application/json"`, ask.Instructions, ask.Input} {
				if !strings.Contains(string(body), want) {
					t.Errorf("body lacks %s: %s", want, body)
				}
			}
			reply(200, answering(`{"route":"price"}`))(w, r)
		})
	got, err := c.Generate(context.Background(), ask)
	if err != nil {
		t.Fatal(err)
	}
	if got.JSON != `{"route":"price"}` || got.Model != "gemini-3.5-flash-lite" || got.InputTokens != 200 || got.OutputTokens != 20 || *calls != 2 {
		t.Errorf("got %+v after %d calls", got, *calls)
	}
}

func TestThinkingLevel(t *testing.T) {
	c, _ := serve(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"thinkingLevel":"LOW"`) {
			t.Errorf("body: %s", body)
		}
		reply(200, answering(`{}`))(w, r)
	})
	req := ask
	req.Thinking = ThinkingLow
	if _, err := c.Generate(context.Background(), req); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
		calls  int
	}{
		"bad key":     {400, `{"error":{"code":400,"message":"API key not valid"}}`, 1},
		"always busy": {503, `{"error":{"code":503,"message":"busy"}}`, attempts},
		"empty":       {200, answering(" "), 1},
	} {
		c, calls := serve(t, reply(tc.status, tc.body))
		_, err := c.Generate(context.Background(), ask)
		if err == nil || *calls != tc.calls {
			t.Errorf("%s: err %v after %d calls", name, err, *calls)
		}
	}
}
