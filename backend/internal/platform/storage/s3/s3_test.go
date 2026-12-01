package s3

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Presigning happens offline, so what a URL allows can be checked without a bucket.
func TestPresignPut(t *testing.T) {
	s, err := New(Config{
		Endpoint: "https://account.r2.cloudflarestorage.com", Region: "auto", Bucket: "photos",
		AccessKeyID: "key", SecretAccessKey: "secret", PublicURL: "https://img.example.com/",
	})
	if err != nil {
		t.Fatal(err)
	}
	up, err := s.PresignPut(context.Background(), "pending/a/b", "image/jpeg", 1234, 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if u.Path != "/photos/pending/a/b" || q.Get("X-Amz-Expires") != "600" || q.Get("X-Amz-Signature") == "" {
		t.Errorf("unexpected URL %s", u)
	}
	if got := q.Get("X-Amz-SignedHeaders"); got != "content-length;content-type;host" {
		t.Errorf("signed headers = %q, want the size and type pinned", got)
	}
	if len(up.Headers) != 1 || up.Headers["Content-Type"] != "image/jpeg" {
		t.Errorf("headers for the browser = %v", up.Headers)
	}
	// A browser can't send an SDK checksum, so none may be asked for.
	if strings.Contains(strings.ToLower(up.URL), "checksum") {
		t.Errorf("URL asks for a checksum: %s", up.URL)
	}
	if s.URL("x.jpg") != "https://img.example.com/x.jpg" {
		t.Errorf("public URL = %q", s.URL("x.jpg"))
	}
}
