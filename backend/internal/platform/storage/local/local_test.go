package local

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPutServeDelete(t *testing.T) {
	ctx := context.Background()
	s, err := New(t.TempDir(), "/api/files")
	if err != nil {
		t.Fatal(err)
	}
	key := "workspaces/w/rooms/r/p.jpg"
	if err := s.Put(ctx, key, "image/jpeg", strings.NewReader("jpeg bytes"), 10); err != nil {
		t.Fatal(err)
	}
	if got := s.URL(key); got != "/api/files/"+key {
		t.Errorf("URL = %q", got)
	}

	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	get := func(path string) (int, string) {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	if code, body := get("/" + key); code != 200 || body != "jpeg bytes" {
		t.Errorf("serve: %d %q", code, body)
	}
	if code, _ := get("/workspaces/w/"); code != 404 {
		t.Errorf("directory listing should be hidden, got %d", code)
	}

	if err := s.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Errorf("deleting twice should be fine: %v", err)
	}
	if err := s.Put(ctx, "../outside.jpg", "image/jpeg", strings.NewReader("x"), 1); err == nil {
		t.Error("a key leaving the directory should be refused")
	}
}
