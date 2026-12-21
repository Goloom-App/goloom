package provider

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"git.f4mily.net/goloom/internal/domain"
)

func TestInstagramAuthorization(t *testing.T) {
	p := NewInstagramProvider()
	raw, err := p.BuildAuthorizationURL(domain.ProviderInstance{ClientID: "app", AuthorizationEndpoint: "https://other.invalid"}, "state", "https://example.org/callback")
	u, _ := url.Parse(raw)
	if err != nil || u.Host != "www.instagram.com" || u.Query().Get("state") != "state" || u.Query().Get("scope") != "instagram_business_basic,instagram_business_content_publish" {
		t.Fatalf("unexpected authorization %s %v", raw, err)
	}
	if _, err := p.Publish(context.Background(), domain.SocialAccount{}, PublishAuth{}, PublishRequest{}); err == nil {
		t.Fatal("empty post accepted")
	}
}

type instagramTransport func(*http.Request) (*http.Response, error)

func (f instagramTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestInstagramPublication(t *testing.T) {
	for _, tc := range []struct {
		name               string
		quota, status      string
		publish, link      int
		wantErr, uncertain bool
	}{
		{"success", "0", "FINISHED", 200, 200, false, false}, {"quota", "100", "FINISHED", 200, 200, true, false}, {"failed container", "0", "ERROR", 200, 200, true, false}, {"ambiguous publish", "0", "FINISHED", 500, 200, true, true}, {"missing permalink", "0", "FINISHED", 200, 404, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewInstagramProvider()
			publishes := 0
			p.client.Transport = instagramTransport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Host != "graph.instagram.com" || r.Header.Get("Authorization") != "Bearer secret" {
					t.Fatal("wrong API or token")
				}
				status := 200
				body := ""
				switch r.URL.Path {
				case "/v25.0/1/content_publishing_limit":
					body = `{"data":[{"quota_usage":` + tc.quota + `,"config":{"quota_total":100}}]}`
				case "/v25.0/1/media":
					if r.FormValue("image_url") != "https://images.example/file" || r.FormValue("caption") != "caption" {
						t.Fatal("wrong container")
					}
					body = `{"id":"2"}`
				case "/v25.0/2":
					body = `{"status_code":"` + tc.status + `"}`
				case "/v25.0/1/media_publish":
					publishes++
					if r.FormValue("creation_id") != "2" {
						t.Fatal("wrong container ID")
					}
					status = tc.publish
					body = `{"id":"3"}`
				case "/v25.0/3":
					status = tc.link
					body = `{"permalink":"https://www.instagram.com/p/photo/"}`
				default:
					t.Fatal(r.URL.Path)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			result, err := p.Publish(context.Background(), domain.SocialAccount{RemoteAccountID: "1"}, PublishAuth{AccessToken: "secret"}, PublishRequest{Content: "caption", MediaIDs: []string{"https://images.example/file"}})
			if (err != nil) != tc.wantErr || publishes > 1 {
				t.Fatalf("publish count %d err %v", publishes, err)
			}
			var rejected *PublicationRejectedError
			if err != nil && errors.As(err, &rejected) == tc.uncertain {
				t.Fatal(err)
			}
			if err == nil && (result.RemoteID != "3" || (result.URL != "") != (tc.link == 200)) {
				t.Fatal(result)
			}
		})
	}
}

func TestInstagramOAuthCredentials(t *testing.T) {
	p := NewInstagramProvider()
	p.client.Transport = instagramTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Path {
		case "/oauth/access_token":
			if r.FormValue("code") != "code" || r.FormValue("client_secret") != "secret" {
				t.Fatal("missing exchange credentials")
			}
			body = `{"access_token":"short"}`
		case "/access_token":
			if r.FormValue("access_token") != "short" {
				t.Fatal("missing short token")
			}
			body = `{"access_token":"long","expires_in":5184000}`
		case "/v25.0/me":
			if r.Header.Get("Authorization") != "Bearer long" {
				t.Fatal("invalid identity token")
			}
			body = `{"user_id":"123","username":"user","account_type":"BUSINESS"}`
		case "/refresh_access_token":
			if r.FormValue("access_token") != "long" {
				t.Fatal("invalid refresh credential")
			}
			body = `{"access_token":"renewed","expires_in":5184000}`
		default:
			t.Fatal(r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	instance := domain.ProviderInstance{ID: "app"}
	a, err := p.ConnectAccountOAuthCallback(context.Background(), instance, "secret", "https://host/callback", "code")
	if err != nil || a.RemoteAccountID != "123" || a.RefreshToken != "long" || a.AccessTokenExpiresAt == nil {
		t.Fatalf("invalid account, err %v", err)
	}
	token, refresh, expires, err := p.RefreshAccessToken(context.Background(), instance, "", a.RefreshToken)
	if err != nil || token != "renewed" || refresh != token || expires == nil {
		t.Fatal("invalid refresh")
	}
}

func TestInstagramRevokedAuthorization(t *testing.T) {
	p := NewInstagramProvider()
	p.client.Transport = instagramTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader(`{"error":{"code":190,"message":"sensitive"}}`))}, nil
	})
	_, err := p.Publish(t.Context(), domain.SocialAccount{RemoteAccountID: "1"}, PublishAuth{AccessToken: "secret"}, PublishRequest{MediaIDs: []string{"https://example.org/photo"}})
	if err == nil || !strings.Contains(err.Error(), "reconnect") || strings.Contains(err.Error(), "sensitive") {
		t.Fatal(err)
	}
}

func TestInstagramReadinessTimeout(t *testing.T) {
	p := NewInstagramProvider()
	p.pollInterval = 0
	polls := 0
	p.client.Transport = instagramTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Path {
		case "/v25.0/1/content_publishing_limit":
			body = `{"data":[{"quota_usage":0,"config":{"quota_total":100}}]}`
		case "/v25.0/1/media":
			body = `{"id":"2"}`
		case "/v25.0/2":
			polls++
			body = `{"status_code":"IN_PROGRESS"}`
		default:
			t.Fatal("published before ready")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	_, err := p.Publish(t.Context(), domain.SocialAccount{RemoteAccountID: "1"}, PublishAuth{AccessToken: "secret"}, PublishRequest{MediaIDs: []string{"https://example.org/photo"}})
	var rejected *PublicationRejectedError
	if !errors.As(err, &rejected) || polls != 5 {
		t.Fatal(err, polls)
	}
}

func TestInstagramIdentityFormats(t *testing.T) {
	for _, tc := range []struct {
		id, kind string
		valid    bool
	}{{"123", "MEDIA_CREATOR", true}, {`"123"`, "BUSINESS", true}, {`"123"`, "PERSONAL", false}} {
		p := NewInstagramProvider()
		p.client.Transport = instagramTransport(func(r *http.Request) (*http.Response, error) {
			body := `{"access_token":"access","expires_in":5184000}`
			if r.URL.Path == "/v25.0/me" {
				body = `{"user_id":` + tc.id + `,"username":"creator","account_type":"` + tc.kind + `"}`
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		a, err := p.ConnectAccountOAuthCallback(t.Context(), domain.ProviderInstance{}, "secret", "https://example.org/callback", "code")
		if (err == nil) != tc.valid || tc.valid && a.RemoteAccountID != "123" {
			t.Fatal(tc, err)
		}
	}
}

func TestInstagramRejectsRestrictedVisibilityBeforeNetwork(t *testing.T) {
	p := NewInstagramProvider()
	p.client.Transport = instagramTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("restricted post reached Meta")
		return nil, nil
	})
	for _, v := range []string{"private", "direct", "unlisted", "unknown"} {
		_, err := p.Publish(t.Context(), domain.SocialAccount{RemoteAccountID: "1"}, PublishAuth{AccessToken: "secret"}, PublishRequest{Visibility: v, MediaIDs: []string{"https://example.org/photo"}})
		var rejected *PublicationRejectedError
		if !errors.As(err, &rejected) || !strings.Contains(err.Error(), "visibility") {
			t.Fatal(v, err)
		}
	}
}
