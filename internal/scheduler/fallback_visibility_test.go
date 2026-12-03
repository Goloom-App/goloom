package scheduler

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"git.f4mily.net/goloom/internal/domain"
	"git.f4mily.net/goloom/internal/provider"
	"git.f4mily.net/goloom/internal/rss"
)

func TestMaterializeRecurringOutputMode(t *testing.T) {
	for _, tt := range []struct {
		mode domain.AutomationOutputMode
		want domain.PostStatus
	}{
		{domain.AutomationOutputDraft, domain.PostStatusDraft},
		{domain.AutomationOutputScheduled, domain.PostStatusPending},
		{domain.AutomationOutputPublishNow, domain.PostStatusPending},
	} {
		for _, failAI := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dispatch-fallback=%t", tt.mode, failAI), func(t *testing.T) {
				ctx := context.Background()
				s, manager, team, user := newRecurringAIFixture(t, false)
				if _, err := s.UpdateTeam(ctx, team.ID, domain.UpdateTeamInput{Name: team.Name, IsAIEnabled: boolPtr(failAI)}); err != nil {
					t.Fatal(err)
				}
				acc, err := s.CreateAccount(ctx, team.ID, domain.ConnectedAccount{Provider: "mastodon", InstanceURL: "https://example.test", Username: "fallback", AccessToken: "tok", AuthType: domain.AccountAuthTypeOAuthToken})
				if err != nil {
					t.Fatal(err)
				}
				tpl, err := s.CreatePostTemplate(ctx, team.ID, domain.AuthenticatedPrincipal{User: user}, domain.CreatePostTemplateInput{
					Title: "Event {counter}", Content: "Event content", TargetAccountIDs: []string{acc.ID},
					RecurrenceJSON: `{"kind":"weekly","weekdays":[1],"hour":9,"minute":0,"timezone":"UTC"}`,
					Enabled:        boolPtr(true), OutputMode: tt.mode, AiEnhanceEnabled: boolPtr(failAI),
					AnnouncementEnabled: boolPtr(true), AiEnhanceAnnouncement: boolPtr(failAI),
					AnnouncementTitle: "Announcement {counter}", AnnouncementContent: "Announcement content",
					AnnouncementDaysBefore: intPtr(2), CounterNext: intPtr(3), AnnouncementCounterNext: intPtr(4),
					Visibility: domain.PostVisibilityPrivate,
				})
				if err != nil {
					t.Fatal(err)
				}
				// Pin the next slot so draft and scheduled modes have a stable date to preserve.
				at := time.Now().UTC().Truncate(time.Second).Add(72 * time.Hour)
				if err := s.SetPostTemplateMaterializationState(ctx, tpl.ID, &at, 3, 4); err != nil {
					t.Fatal(err)
				}
				svc := New(testLogger(), s, provider.NewRegistry(), time.Minute, 1, 0, 0, 0, 0, manager)
				before := time.Now().UTC()
				if advanced, err := svc.materializeTemplateOccurrence(ctx, &tpl, at); err != nil || !advanced {
					t.Fatalf("materialize advanced=%t err=%v", advanced, err)
				}
				after := time.Now().UTC()
				linked, err := s.ListPostTemplateLinkedPosts(ctx, team.ID, tpl.ID)
				if err != nil || len(linked) != 2 {
					t.Fatalf("linked posts=%d err=%v, want the main post and its announcement", len(linked), err)
				}
				byRole := make(map[string]domain.PostTemplateLinkedPost)
				for _, item := range linked {
					byRole[item.TemplatePostRole] = item
				}
				for _, want := range []struct {
					role, title, content string
					date                 time.Time
					counter              int
				}{
					{domain.TemplatePostRoleMain, "Event 3", "Event content", at, 3},
					{domain.TemplatePostRoleAnnouncement, "Announcement 4", "Announcement content", at.Add(-48 * time.Hour), 4},
				} {
					item := byRole[want.role]
					post, err := s.GetScheduledPost(ctx, team.ID, item.ID)
					if err != nil {
						t.Fatalf("get %s post: %v", want.role, err)
					}
					if post.Status != tt.want || post.Title != want.title || post.Content != want.content ||
						post.Visibility != domain.PostVisibilityPrivate || post.Source != domain.PostSourceAutomation ||
						!reflect.DeepEqual(post.TargetAccounts, []string{acc.ID}) {
						t.Errorf("%s post has wrong status or content: %+v", want.role, post)
					}
					if !item.TemplateOccurrenceAt.Equal(at) || item.TemplateCounter == nil || *item.TemplateCounter != want.counter {
						t.Errorf("%s post lost occurrence or counter: %+v", want.role, item)
					}
					if tt.mode == domain.AutomationOutputPublishNow && want.role == domain.TemplatePostRoleMain {
						if post.ScheduledAt.Before(before) || post.ScheduledAt.After(after) {
							t.Errorf("publish-now date %s outside materialization window", post.ScheduledAt)
						}
					} else if !post.ScheduledAt.Equal(want.date) {
						t.Errorf("%s date=%s, want %s", want.role, post.ScheduledAt, want.date)
					}
					if failAI && (post.AIFallbackReason == nil || *post.AIFallbackReason != "dispatch_failed") {
						t.Errorf("%s fallback reason=%v", want.role, post.AIFallbackReason)
					}
					if !failAI && post.AIFallbackReason != nil {
						t.Errorf("%s unexpectedly used fallback", want.role)
					}
				}
			})
		}
	}
}

func TestRSSDispatchFailureCreatesVisibleFallback(t *testing.T) {
	for _, useGUID := range []bool{false, true} {
		t.Run(map[bool]string{false: "link", true: "guid"}[useGUID], func(t *testing.T) {
			ctx := context.Background()
			s, manager, team, _ := newRecurringAIFixture(t, false)
			enabled := true
			if _, err := s.UpdateTeam(ctx, team.ID, domain.UpdateTeamInput{Name: team.Name, IsAIEnabled: &enabled}); err != nil {
				t.Fatal(err)
			}
			acc, err := s.CreateAccount(ctx, team.ID, domain.ConnectedAccount{Provider: "mastodon", InstanceURL: "https://example.test", Username: "fallback", AccessToken: "tok", AuthType: domain.AccountAuthTypeOAuthToken})
			if err != nil {
				t.Fatal(err)
			}
			feed, err := s.CreateRSSFeedConfig(ctx, team.ID, domain.RSSFeedConfig{FeedURL: "https://example.test/feed", Name: "Fallback", TargetAccountIDs: []string{acc.ID}, AiEnhanceEnabled: true, ContentTemplate: "{title}"})
			if err != nil {
				t.Fatal(err)
			}
			logger, logs := captureLogger()
			svc := New(logger, s, provider.NewRegistry(), time.Minute, 1, 0, 0, 0, 0, manager)
			itemKey := "https://rss-user:rss-password@example.test/item?token=rss-secret"
			item := rss.Item{Link: itemKey, Title: "Template content", PublishedAt: time.Now().UTC()}
			if useGUID {
				item.GUID = itemKey
			}
			created, err := svc.createPostFromRSSItem(ctx, feed, item)
			if err != nil {
				t.Fatal(err)
			}
			if !created {
				t.Fatal("dispatch failure lost RSS item")
			}
			posts, err := s.ListTeamPosts(ctx, team.ID)
			if err != nil {
				t.Fatal(err)
			}
			if len(posts) != 1 {
				t.Fatalf("posts=%d", len(posts))
			}
			if posts[0].AIFallbackReason == nil || *posts[0].AIFallbackReason != "dispatch_failed" {
				t.Fatalf("fallback reason=%v", posts[0].AIFallbackReason)
			}
			for _, secret := range []string{itemKey, "rss-user", "rss-password", "rss-secret"} {
				if strings.Contains(logs.String(), secret) {
					t.Errorf("RSS logs expose credential-bearing item key: %q", secret)
				}
			}
			for _, msg := range []string{"rss import: ai enhancement unavailable, using template", "rss automation: used template fallback"} {
				entry := logLine(t, logs, msg)
				if msg == "rss automation: used template fallback" && entry["item_key_hash"] != sourceKey(itemKey) {
					t.Error("fallback log missing item key hash")
				}
			}
			created, err = svc.createPostFromRSSItem(ctx, feed, item)
			if err != nil || created {
				t.Fatalf("fallback imported twice: created=%v err=%v", created, err)
			}
		})
	}
}
