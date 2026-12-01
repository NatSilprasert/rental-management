package jev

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

var ask = ChoiceRequest{State: "ห้องเท่าไหร่", Instructions: "เรื่องอะไร", Criteria: map[string]string{"price": "ถามราคา", "other": "อื่นๆ"}}

// serve answers each request with the next of the replies.
func serve(t *testing.T, replies ...func(http.ResponseWriter, *http.Request)) (*Client, *int) {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		replies[min(calls, len(replies))-1](w, r)
	}))
	t.Cleanup(srv.Close)
	c, err := New(Config{APIKey: "test-key", BaseURL: srv.URL})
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

const answer = `{"model":"jev-1.14.0","answers":{"choice":{"type":"choice","choice":"price","confidence":0.8,
"probabilities":{"price":0.9,"other":0.1}}},"usage":{"input_tokens":120,"output_tokens":12}}`

func TestChoose(t *testing.T) {
	c, calls := serve(t, reply(429, `{}`), func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/systemone" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("request: %s %s %q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
		}
		var body request
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		q := body.Questions[questionName]
		if body.Model != DefaultModel || body.State != ask.State || q.Type != "choice" ||
			q.Instructions != ask.Instructions || q.Criteria["price"] != "ถามราคา" {
			t.Errorf("body: %+v", body)
		}
		reply(200, answer)(w, r)
	})
	got, err := c.Choose(context.Background(), ask)
	if err != nil {
		t.Fatal(err)
	}
	if got.Choice != "price" || got.Confidence != 0.8 || got.Probabilities["other"] != 0.1 ||
		got.Model != "jev-1.14.0" || got.InputTokens != 120 || got.OutputTokens != 12 || *calls != 2 {
		t.Errorf("got %+v after %d calls", got, *calls)
	}
}

func TestChooseErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
		calls  int
	}{
		"bad key":        {401, `{"detail":"no"}`, 1},
		"always busy":    {529, `{}`, attempts},
		"unknown choice": {200, strings.Replace(answer, `"choice":"price"`, `"choice":"pets"`, 1), 1},
		"no answer":      {200, `{"answers":{}}`, 1},
	} {
		c, calls := serve(t, reply(tc.status, tc.body))
		_, err := c.Choose(context.Background(), ask)
		if err == nil || *calls != tc.calls || strings.Contains(err.Error(), "test-key") {
			t.Errorf("%s: err %v after %d calls", name, err, *calls)
		}
	}
}
