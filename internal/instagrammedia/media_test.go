package instagrammedia

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"git.f4mily.net/goloom/internal/domain"
)

type library struct{ item domain.MediaItem }

func (l *library) GetMediaItemByID(_ context.Context, team, id string) (domain.MediaItem, error) {
	if team != l.item.TeamID || id != l.item.ID {
		return domain.MediaItem{}, domain.ErrNotFound
	}
	return l.item, nil
}

func TestDelivery(t *testing.T) {
	ctx := t.Context()
	file := t.TempDir() + "/photo"
	l := &library{domain.MediaItem{TeamID: "team", ID: "one", Sha256: "hash", MimeType: "image/jpeg"}}
	key := strings.Repeat("x", 32)
	path := func(string, string) (string, error) { return file, nil }
	ids := []string{"one"}
	for _, base := range []string{"", "http://example.org", "https://localhost", "https://192.168.1.1", "https://user@example.org", "https://example.org?x=y"} {
		if New(base, key, l, path).Validate(ctx, "team", ids) != PublicRequired {
			t.Fatal(base)
		}
	}
	s := New("https://cdn.example.org/", key, l, path)
	for _, bad := range [][]string{nil, {"one", "two"}, {"https://example.org/x"}, {"unknown"}} {
		if s.Validate(ctx, "team", bad) != PhotoRequired {
			t.Fatal(bad)
		}
	}
	if s.Validate(ctx, "other", ids) != PhotoRequired {
		t.Fatal("foreign team")
	}
	write := func(b []byte) {
		t.Helper()
		if err := os.WriteFile(file, b, 0600); err != nil {
			t.Fatal(err)
		}
		l.item.SizeBytes = int64(len(b))
	}
	write([]byte("fake"))
	if s.Validate(ctx, "team", ids) != PhotoRequired {
		t.Fatal("fake JPEG")
	}
	var b bytes.Buffer
	for _, tc := range []struct {
		w, h int
		want string
	}{{79, 100, PhotoRequired}, {192, 100, PhotoRequired}, {191, 100, ""}, {80, 100, ""}} {
		b.Reset()
		if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, tc.w, tc.h)), nil); err != nil {
			t.Fatal(err)
		}
		write(b.Bytes())
		if got := s.Validate(ctx, "team", ids); got != tc.want {
			t.Fatal(tc, got)
		}
	}
	l.item.SizeBytes = 8<<20 + 1
	if s.Validate(ctx, "team", ids) != PhotoRequired {
		t.Fatal("oversize")
	}
	write(b.Bytes())
	now := time.Now()
	s.now = func() time.Time { return now }
	u, err := s.URL(ctx, "team", ids)
	if err != nil || !strings.HasPrefix(u, "https://cdn.example.org/v1/instagram/photo?") {
		t.Fatal(err)
	}
	check := func(raw string, status int) {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", raw, nil))
		if w.Code != status {
			t.Fatal(w.Code, status)
		}
		if status == 200 && (!bytes.Equal(w.Body.Bytes(), b.Bytes()) || w.Header().Get("Cache-Control") != "no-store") {
			t.Fatal("bad response")
		}
	}
	check(u, 200)
	check(u+"x", 404)
	l.item.Sha256 = "changed"
	check(u, 404)
	l.item.Sha256 = "hash"
	now = now.Add(10 * time.Minute)
	check(u, 404)
}
