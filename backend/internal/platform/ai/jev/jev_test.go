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

var ask = AskRequest{
	State: "มีสตูดิโอว่างไหม",
	Questions: []Question{
		{Name: "route", Instructions: "เรื่องอะไร", Criteria: map[string]string{"room_search": "หาห้อง", "off_topic": "อื่นๆ"}},
		{Name: "room_type", Instructions: "ประเภทไหน", Criteria: map[string]string{"studio": "สตูดิโอ", "unspecified": "ไม่ระบุ"}},
	},
}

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

const answer = `{"model":"jev-1.14.0","answers":{
"route":{"type":"choice","choice":"room_search","confidence":0.8,"probabilities":{"room_search":0.9,"off_topic":0.1}},
"room_type":{"type":"choice","choice":"studio","confidence":0.99}},
"usage":{"input_tokens":120,"output_tokens":12}}`

func TestAsk(t *testing.T) {
	c, calls := serve(t, reply(429, `{}`), func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/systemone" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("request: %s %s %q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
		}
		var body request
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		// Every question travels in the one request.
		if body.Model != DefaultModel || body.State != ask.State || len(body.Questions) != 2 ||
			body.Questions["route"].Type != "choice" || body.Questions["room_type"].Criteria["studio"] != "สตูดิโอ" {
			t.Errorf("body: %+v", body)
		}
		reply(200, answer)(w, r)
	})
	got, err := c.Ask(context.Background(), ask)
	if err != nil {
		t.Fatal(err)
	}
	if r := got.Answers["route"]; r.Choice != "room_search" || r.Confidence != 0.8 || r.Probabilities["off_topic"] != 0.1 {
		t.Errorf("route: %+v", r)
	}
	if got.Answers["room_type"].Choice != "studio" || got.Model != "jev-1.14.0" || got.InputTokens != 120 || got.OutputTokens != 12 || *calls != 2 {
		t.Errorf("got %+v after %d calls", got, *calls)
	}
}

func TestAskErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
		calls  int
	}{
		"bad key":        {401, `{"detail":"no"}`, 1},
		"always busy":    {529, `{}`, attempts},
		"unknown choice": {200, strings.Replace(answer, `"choice":"studio"`, `"choice":"loft"`, 1), 1},
		"missing answer": {200, `{"answers":{"route":{"choice":"room_search","confidence":1}}}`, 1},
		"no answers":     {200, `{"answers":{}}`, 1},
	} {
		c, calls := serve(t, reply(tc.status, tc.body))
		_, err := c.Ask(context.Background(), ask)
		if err == nil || *calls != tc.calls || strings.Contains(err.Error(), "test-key") {
			t.Errorf("%s: err %v after %d calls", name, err, *calls)
		}
	}

	c, calls := serve(t, reply(200, answer))
	for name, bad := range map[string]AskRequest{
		"no questions":  {State: "x"},
		"no choices":    {State: "x", Questions: []Question{{Name: "a"}}},
		"repeated name": {State: "x", Questions: []Question{ask.Questions[0], ask.Questions[0]}},
	} {
		if _, err := c.Ask(context.Background(), bad); err == nil {
			t.Errorf("%s should be refused", name)
		}
	}
	if *calls != 0 {
		t.Errorf("a bad request was sent (%d calls)", *calls)
	}
}
