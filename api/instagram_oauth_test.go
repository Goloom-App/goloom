package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"git.f4mily.net/goloom/internal/domain"
	"git.f4mily.net/goloom/internal/provider"
	"git.f4mily.net/goloom/internal/security"
)

type instagramOAuthFixture struct{ auditOAuthProvider }

func (instagramOAuthFixture) Name() string { return "instagram" }

func (instagramOAuthFixture) ConnectAccountOAuthCallback(_ context.Context, i domain.ProviderInstance, _, _, code string) (domain.ConnectedAccount, error) {
	return domain.ConnectedAccount{Provider: "instagram", AuthType: domain.AccountAuthTypeOAuthToken, ProviderInstanceID: i.ID, InstanceURL: "https://graph.instagram.com", RemoteAccountID: "123", Username: "creator", AccessToken: code}, nil
}

func TestInstagramReconnectPreservesAccount(t *testing.T) {
	s := newValidationMemoryStore(t)
	a := newTestAPI(t, s)
	ctx := context.Background()
	u, err := s.UpsertOIDCUser(ctx, "ig-actor", "ig@test.test", "Actor")
	if err != nil {
		t.Fatal(err)
	}
	team, err := s.CreateTeam(ctx, u.ID, domain.CreateTeamInput{Name: "Instagram team"})
	if err != nil {
		t.Fatal(err)
	}
	a.config.PublicBaseURL = "https://app.test"
	a.providers = provider.NewRegistry(provider.NewInstagramProvider())
	principal := security.WithPrincipal(ctx, domain.AuthenticatedPrincipal{User: u})
	add := httptest.NewRequest("POST", "/v1/admin/provider-instances", strings.NewReader(`{"provider":"instagram","name":"Meta","client_id":"app","client_secret":"app-credential"}`)).WithContext(principal)
	added := httptest.NewRecorder()
	a.handleCreateProviderInstance(added, add)
	var instance domain.ProviderInstance
	if added.Code != 201 || strings.Contains(added.Body.String(), "app-credential") || json.Unmarshal(added.Body.Bytes(), &instance) != nil {
		t.Fatalf("admin create %d", added.Code)
	}
	var firstID string
	for _, code := range []string{"initial-token", "replacement-token"} {
		a.providers = provider.NewRegistry(provider.NewInstagramProvider())
		start := httptest.NewRequest("POST", "/", strings.NewReader(`{"provider_instance_id":"`+instance.ID+`"}`)).WithContext(principal)
		start.SetPathValue("teamID", team.ID)
		started := httptest.NewRecorder()
		a.handleStartInstagramOAuth(started, start)
		var response oauthAuthorizationResponse
		if started.Code != 200 || json.Unmarshal(started.Body.Bytes(), &response) != nil {
			t.Fatalf("start %d", started.Code)
		}
		authorize, err := url.Parse(response.AuthorizationURL)
		if err != nil {
			t.Fatal(err)
		}
		state := authorize.Query().Get("state")
		cookies := started.Result().Cookies()
		if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteLaxMode {
			t.Fatal("missing protected browser binding")
		}
		a.providers = provider.NewRegistry(instagramOAuthFixture{})
		req := httptest.NewRequest(http.MethodGet, "/v1/oauth/instagram/callback?code="+code+"&state="+url.QueryEscape(state), nil)
		wrong := httptest.NewRecorder()
		a.handleMastodonOAuthCallback(wrong, req)
		if wrong.Code != 400 {
			t.Fatalf("cross-provider callback returned %d", wrong.Code)
		}
		missing := httptest.NewRecorder()
		a.handleInstagramOAuthCallback(missing, req)
		if missing.Code != 400 {
			t.Fatal("callback accepted without browser cookie")
		}
		req.AddCookie(cookies[0])
		w := httptest.NewRecorder()
		a.handleInstagramOAuthCallback(w, req)
		if len(w.Result().Cookies()) != 1 || w.Result().Cookies()[0].MaxAge >= 0 {
			t.Fatal("browser binding not cleared")
		}
		if w.Code != 303 || w.Result().Header.Get("Location") == "" {
			t.Fatalf("callback %d", w.Code)
		}
		accounts, err := s.ListTeamAccounts(ctx, team.ID)
		if err != nil || len(accounts) != 1 {
			t.Fatalf("accounts count %d, err %v, location %s", len(accounts), err, w.Header().Get("Location"))
		}
		acc, err := s.GetAccountByID(ctx, accounts[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		if firstID != "" && firstID != acc.ID {
			t.Fatal("reconnect replaced account ID")
		}
		firstID = acc.ID
		token, err := s.DecryptAccessToken(acc)
		if err != nil || token != code {
			t.Fatal("unexpected saved credential")
		}
	}
}

func TestInstagramRejectManualCredentials(t *testing.T) {
	s := newValidationMemoryStore(t)
	a := newTestAPI(t, s)
	u, err := s.UpsertOIDCUser(t.Context(), "owner", "owner@test.test", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	team, err := s.CreateTeam(t.Context(), u.ID, domain.CreateTeamInput{Name: "team"})
	if err != nil {
		t.Fatal(err)
	}
	account, err := s.CreateAccount(t.Context(), team.ID, domain.ConnectedAccount{Provider: "instagram", AuthType: domain.AccountAuthTypeOAuthToken, InstanceURL: "https://graph.instagram.com", Username: "user", AccessToken: "original"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("PATCH", "/", strings.NewReader(`{"access_token":"replacement"}`)).WithContext(security.WithPrincipal(t.Context(), domain.AuthenticatedPrincipal{User: u}))
	req.SetPathValue("teamID", team.ID)
	req.SetPathValue("accountID", account.ID)
	w := httptest.NewRecorder()
	a.handleUpdateAccount(w, req)
	if w.Code != 400 {
		t.Fatalf("manual token patch got %d", w.Code)
	}
}
