package postgres_test

import (
	"context"
	"testing"
	"time"

	"git.f4mily.net/goloom/internal/domain"
	"github.com/google/uuid"
)

func TestInstagramSchedulerQueues(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	truncateUsers(t)
	id := uuid.NewString()
	user, err := s.UpsertOIDCUser(ctx, id, id+"@test.local", "tester")
	if err != nil {
		t.Fatal(err)
	}
	team, err := s.CreateTeam(ctx, user.ID, domain.CreateTeamInput{Name: id})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, provider := range []string{"mastodon", "instagram"} {
		expiry := now.Add(-time.Hour)
		if provider == "instagram" {
			expiry = now.Add(time.Hour)
		}
		account, err := s.CreateAccount(ctx, team.ID, domain.ConnectedAccount{Provider: provider, AuthType: domain.AccountAuthTypeOAuthToken, InstanceURL: "https://example.com", Username: provider, AccessToken: "t", AccessTokenExpiresAt: &expiry})
		if err != nil {
			t.Fatal(err)
		}
		if provider == "instagram" {
			post, err := s.CreateScheduledPost(ctx, team.ID, domain.AuthenticatedPrincipal{User: user}, domain.CreatePostInput{Content: "photo", ScheduledAt: now, TargetAccounts: []string{account.ID}})
			if err != nil {
				t.Fatal(err)
			}
			if err := s.MarkPostResult(ctx, post.ID, 1, domain.PostStatusPosted, "", nil); err != nil {
				t.Fatal(err)
			}
			if err := s.MarkPostTargetResult(ctx, post.ID, account.ID, domain.PostStatusPosted, "https://example.com/post", "", nil, ""); err != nil {
				t.Fatal(err)
			}
		}
	}
	health, err := s.ListOAuthAccountsWithAccessTokenExpiringBefore(ctx, now.Add(2*time.Hour), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(health) != 2 {
		t.Fatalf("expected separate expiry and renewal batches, got %v", health)
	}
	accounts, err := s.ListAccountsForMetricsSync(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range accounts {
		if a.Provider == "instagram" {
			t.Fatal("Instagram account queued for metrics")
		}
	}
	targets, err := s.ListPostedTargetsForMetricSync(ctx, now.Add(-time.Hour), "", 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range targets {
		if target.Account.Provider == "instagram" {
			t.Fatal("Instagram target queued for metrics")
		}
	}
}

func TestInstagramStaleRenewal(t *testing.T) {
	ctx := t.Context()
	s := newTestStore(t)
	id := uuid.NewString()
	user, err := s.UpsertOIDCUser(ctx, id, id+"@test.local", "editor")
	if err != nil {
		t.Fatal(err)
	}
	team, err := s.CreateTeam(ctx, user.ID, domain.CreateTeamInput{Name: id})
	if err != nil {
		t.Fatal(err)
	}
	account, err := s.CreateAccount(ctx, team.ID, domain.ConnectedAccount{Provider: "instagram", AuthType: domain.AccountAuthTypeOAuthToken, Username: id, InstanceURL: "https://graph.instagram.com", AccessToken: "initial"})
	if err != nil {
		t.Fatal(err)
	}
	old, err := s.GetAccountByID(ctx, account.ID)
	if err != nil || old.AccessTokenCiphertext == "" {
		t.Fatal("missing initial credentials", err)
	}
	expiry := time.Now().UTC().Truncate(time.Second).Add(time.Hour)
	if err := s.UpdateSocialAccountTokens(ctx, account.ID, "reconnected", "new-refresh", &expiry, ""); err != nil {
		t.Fatal(err)
	}
	for _, refresh := range []string{"", "stale-refresh"} {
		if err := s.UpdateSocialAccountTokens(ctx, account.ID, "stale", refresh, nil, old.AccessTokenCiphertext); err != nil {
			t.Fatal(err)
		}
	}
	current, err := s.GetAccountByID(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.DecryptAccessToken(current)
	if err != nil || token != "reconnected" || current.AccessTokenExpiresAt == nil || !current.AccessTokenExpiresAt.Equal(expiry) {
		t.Fatal("reconnect lost")
	}
}
