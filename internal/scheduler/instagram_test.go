package scheduler

import (
	"context"
	"image"
	"image/jpeg"
	"os"
	"strings"
	"testing"
	"time"

	"git.f4mily.net/goloom/internal/domain"
	"git.f4mily.net/goloom/internal/instagrammedia"
	"git.f4mily.net/goloom/internal/postvalidate"
	"git.f4mily.net/goloom/internal/provider"
)

type photoStore struct {
	*mockStore
	item domain.MediaItem
}

func (s photoStore) GetMediaItemByID(_ context.Context, team, id string) (domain.MediaItem, error) {
	if team != s.item.TeamID || id != s.item.ID {
		return domain.MediaItem{}, domain.ErrNotFound
	}
	return s.item, nil
}

func TestInstagramTarget(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "photo")
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, image.NewGray(image.Rect(0, 0, 20, 20)), nil); err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	account := domain.SocialAccount{ID: "ig", Provider: "instagram", TeamID: "team"}
	post := domain.ScheduledPost{ID: "post", TeamID: "team", Content: "caption", MediaIDs: []string{"other", "photo"}, MediaExcludeByAccount: map[string][]string{"ig": {"other"}}}
	for _, tc := range []struct {
		name       string
		configured bool
		err        error
		status     domain.PostStatus
	}{
		{"disabled", false, nil, domain.PostStatusFailed}, {"posted", true, nil, domain.PostStatusPosted}, {"uncertain", true, errPub{}, domain.PostStatusProcessing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := photoStore{&mockStore{loadTargets: []domain.SocialAccount{account}}, domain.MediaItem{TeamID: "team", ID: "photo", MimeType: "image/jpeg", SizeBytes: info.Size()}}
			fp := &fakeProvider{name: "instagram", publishRes: provider.PublishResult{URL: "https://instagram.com/p/ok/", RemoteID: "123"}, publishErr: tc.err}
			reg := provider.NewRegistry(provider.NewInstagramProvider())
			if tc.configured {
				reg.InstagramMedia = instagrammedia.New("https://cdn.example.org", strings.Repeat("x", 32), st, func(string, string) (string, error) { return f.Name(), nil })
			}
			in := domain.CreatePostInput{MediaIDs: post.MediaIDs, MediaExcludeByAccount: post.MediaExcludeByAccount, Content: strings.Repeat("a", 2200)}
			res, err := postvalidate.Check(t.Context(), reg, st.loadTargets, in)
			if err != nil || res.Valid != tc.configured {
				t.Fatal(err, res)
			}
			in.Content += "x"
			if res, _ := postvalidate.Check(t.Context(), reg, st.loadTargets, in); res.Valid {
				t.Fatal("oversize caption")
			}
			in.Content = "ok"
			in.MediaExcludeByAccount = nil
			if res, _ := postvalidate.Check(t.Context(), reg, st.loadTargets, in); res.Valid {
				t.Fatal("multiple images")
			}
			mockReg := provider.NewRegistry(fp)
			mockReg.InstagramMedia = reg.InstagramMedia
			svc := New(testLogger(), st, mockReg, time.Minute, 1, 0, 0, 0, 0, nil)
			svc.processPost(t.Context(), post)
			if len(st.markTargetCalls) != 1 || st.markTargetCalls[0].status != tc.status {
				t.Fatalf("%+v", st.markTargetCalls)
			}
			if !tc.configured {
				if len(fp.published) != 0 {
					t.Fatal("published without config")
				}
				return
			}
			if len(fp.published) != 1 || len(fp.published[0].MediaIDs) != 1 || !strings.HasPrefix(fp.published[0].MediaIDs[0], "https://cdn.example.org/v1/instagram/photo?grant=") {
				t.Fatal("missing temporary photo")
			}
			if tc.err != nil && len(st.markPostCalls) > 0 {
				t.Fatal("scheduled duplicate")
			}
		})
	}
}

func TestUncertainTargetDoesNotBlockLaterTargets(t *testing.T) {
	first := &fakeProvider{name: "first", publishErr: errPub{}}
	second := &fakeProvider{name: "second", publishRes: provider.PublishResult{RemoteID: "123"}}
	st := &mockStore{loadTargets: []domain.SocialAccount{{ID: "a", Provider: "first"}, {ID: "b", Provider: "second"}}}
	svc := New(testLogger(), st, provider.NewRegistry(first, second), time.Minute, 1, 0, 0, 0, 0, nil)
	svc.processPost(t.Context(), domain.ScheduledPost{ID: "post", TeamID: "team", Content: "hello"})
	if len(first.published) != 1 || len(second.published) != 1 || len(st.markPostCalls) != 0 || len(st.markTargetCalls) != 2 || st.markTargetCalls[0].status != domain.PostStatusProcessing || st.markTargetCalls[1].status != domain.PostStatusPosted {
		t.Fatalf("targets %+v post %+v", st.markTargetCalls, st.markPostCalls)
	}
}
