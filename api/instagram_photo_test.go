package api

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"git.f4mily.net/goloom/internal/domain"
	"git.f4mily.net/goloom/internal/instagrammedia"
	"git.f4mily.net/goloom/internal/postservice"
	"git.f4mily.net/goloom/internal/provider"
	"git.f4mily.net/goloom/internal/security"
)

func TestInstagramCrossPostAndPhotoAccess(t *testing.T) {
	ctx := t.Context()
	s := newValidationMemoryStore(t)
	team, _, masto := seedCrossPostAccounts(t, s)
	users, err := s.ListUsers(ctx)
	if err != nil || len(users) != 1 {
		t.Fatal(err)
	}
	ig, err := s.CreateAccount(ctx, team, domain.ConnectedAccount{Provider: "instagram", AuthType: domain.AccountAuthTypeOAuthToken, InstanceURL: "https://graph.instagram.com", Username: "creator", AccessToken: "access"})
	if err != nil {
		t.Fatal(err)
	}
	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, image.NewGray(image.Rect(0, 0, 320, 320)), nil); err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + "/photo.jpg"
	if err := os.WriteFile(path, photo.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	item, err := s.CreateMediaItem(ctx, domain.MediaItem{TeamID: team, Filename: "photo.jpg", MimeType: "image/jpeg", SizeBytes: int64(photo.Len()), Sha256: "photo"})
	if err != nil {
		t.Fatal(err)
	}
	a := newTestAPI(t, s)
	reg := provider.NewRegistry(provider.NewInstagramProvider(), provider.NewMastodonProvider(provider.MastodonRegistrationConfig{}))
	a.providers = reg
	a.posts = postservice.New(s, reg)
	in := domain.CreatePostInput{Title: "Cross-post", Content: "hello", ScheduledAt: time.Now().Add(time.Hour), TargetAccounts: []string{ig.ID, masto}, MediaIDs: []string{item.ID, "extra"}, MediaExcludeByAccount: map[string][]string{ig.ID: {"extra"}}}
	submit := func(status int, code string) {
		t.Helper()
		b, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("POST", "/", bytes.NewReader(b)).WithContext(security.WithPrincipal(ctx, domain.AuthenticatedPrincipal{User: users[0]}))
		r.SetPathValue("teamID", team)
		w := httptest.NewRecorder()
		a.handleCreatePost(w, r)
		if w.Code != status || !strings.Contains(w.Body.String(), code) {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
	}
	submit(422, "instagram_public_media_required")
	reg.InstagramMedia = instagrammedia.New("https://cdn.example.org", strings.Repeat("x", 32), s, func(string, string) (string, error) { return path, nil })
	submit(201, "scheduled")
	for _, visibility := range []string{"private", "direct", "unlisted"} {
		in.Visibility = visibility
		submit(422, "instagram_visibility_unsupported")
	}
	in.Visibility = "public"
	in.MediaExcludeByAccount = nil
	submit(422, "instagram_photo_required")
	raw, err := reg.InstagramMedia.URL(ctx, team, []string{item.ID})
	if err != nil {
		t.Fatal(err)
	}
	h := a.Handler(security.NewLimiter(100, 100), nil)
	for _, tc := range []struct {
		path   string
		status int
	}{{raw, 200}, {raw + "x", 404}, {"/v1/teams/" + team + "/media/" + item.ID + "/preview", 401}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.status || (tc.status == 200 && !bytes.Equal(w.Body.Bytes(), photo.Bytes())) {
			t.Fatalf("got %d, want %d", w.Code, tc.status)
		}
	}
}
