package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"git.f4mily.net/goloom/internal/domain"
)

const instagramGraph = "https://graph.instagram.com"
const instagramAPI = instagramGraph + "/v25.0"
const instagramAuthorize = "https://www.instagram.com/oauth/authorize"
const instagramToken = "https://api.instagram.com/oauth/access_token"
const instagramScopes = "instagram_business_basic,instagram_business_content_publish"

var instagramID = regexp.MustCompile("^[0-9]+$")

type InstagramProvider struct {
	client       *http.Client
	pollInterval time.Duration
}

func NewInstagramProvider() *InstagramProvider {
	return &InstagramProvider{client: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, pollInterval: time.Minute}
}

func (*InstagramProvider) Name() string { return "instagram" }

func (*InstagramProvider) Capabilities(context.Context, domain.SocialAccount) (Capabilities, error) {
	return Capabilities{MaxChars: 2200, MediaTypes: []string{"image/jpeg"}, RequiresMedia: true}, nil
}

func (*InstagramProvider) PrepareProviderInstance(_ context.Context, i domain.CreateProviderInstanceInput) (domain.PreparedProviderInstance, error) {
	if strings.TrimSpace(i.ClientID) == "" || strings.TrimSpace(i.ClientSecret) == "" {
		return domain.PreparedProviderInstance{}, errors.New("Instagram app credentials required")
	}
	return domain.PreparedProviderInstance{Provider: "instagram", Name: i.Name, InstanceURL: instagramGraph, ClientID: i.ClientID, ClientSecret: i.ClientSecret, Scopes: strings.Split(instagramScopes, ","), AuthorizationEndpoint: instagramAuthorize, TokenEndpoint: instagramToken}, nil
}

func (*InstagramProvider) BuildAuthorizationURL(i domain.ProviderInstance, state, redirect string) (string, error) {
	return instagramAuthorize + "?" + url.Values{"client_id": {i.ClientID}, "redirect_uri": {redirect}, "state": {state}, "scope": {instagramScopes}, "response_type": {"code"}, "enable_fb_login": {"0"}, "force_authentication": {"1"}}.Encode(), nil
}

// call discards remote error bodies and transport URLs, which can contain credentials.
func (p *InstagramProvider) call(ctx context.Context, method, path, token string, params url.Values, out any) error {
	var body io.Reader
	if method == "POST" {
		body = strings.NewReader(params.Encode())
	} else if len(params) > 0 {
		path += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, path, body)
	if err != nil {
		return errors.New("invalid Instagram request")
	}
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return errors.New("Instagram request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var failure struct{ Error struct{ Code int } }
		// Never surface upstream messages, which can include a URL or access token.
		_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&failure)
		if failure.Error.Code == 190 || resp.StatusCode == http.StatusUnauthorized {
			return publicationHTTPError(resp.StatusCode, errors.New("Instagram authorization invalid or expired, reconnect account"))
		}
		return publicationHTTPError(resp.StatusCode, fmt.Errorf("Instagram returned HTTP %d", resp.StatusCode))
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		return errors.New("invalid Instagram response")
	}
	return nil
}

type instagramCredentials struct {
	Token   string `json:"access_token"`
	Seconds int64  `json:"expires_in"`
}

func (p *InstagramProvider) credentials(ctx context.Context, path string, params url.Values) (string, string, *time.Time, error) {
	var c instagramCredentials
	err := p.call(ctx, "GET", instagramGraph+path, "", params, &c)
	if err != nil {
		return "", "", nil, err
	}
	if c.Token == "" || c.Seconds <= 0 || c.Seconds > 365*86400 {
		return "", "", nil, errors.New("invalid Instagram token response")
	}
	expiry := time.Now().UTC().Add(time.Duration(c.Seconds) * time.Second)
	return c.Token, c.Token, &expiry, nil
}

func (p *InstagramProvider) RefreshAccessToken(ctx context.Context, _ domain.ProviderInstance, _, token string) (string, string, *time.Time, error) {
	return p.credentials(ctx, "/refresh_access_token", url.Values{"grant_type": {"ig_refresh_token"}, "access_token": {token}})
}

func (p *InstagramProvider) ConnectAccountOAuthCallback(ctx context.Context, i domain.ProviderInstance, secret, redirect, code string) (domain.ConnectedAccount, error) {
	var short instagramCredentials
	var a domain.ConnectedAccount
	err := p.call(ctx, "POST", instagramToken, "", url.Values{"grant_type": {"authorization_code"}, "client_id": {i.ClientID}, "client_secret": {secret}, "redirect_uri": {redirect}, "code": {code}}, &short)
	if err != nil {
		return a, err
	}
	if short.Token == "" {
		return a, errors.New("missing Instagram access token")
	}
	access, refresh, expiry, err := p.credentials(ctx, "/access_token", url.Values{"grant_type": {"ig_exchange_token"}, "client_secret": {secret}, "access_token": {short.Token}})
	if err != nil {
		return a, err
	}
	var me struct {
		ID       json.Number `json:"user_id"`
		Username string
		Type     string `json:"account_type"`
	}
	if err = p.call(ctx, "GET", instagramAPI+"/me", access, url.Values{"fields": {"user_id,username,account_type"}}, &me); err != nil {
		return a, err
	}
	if !instagramID.MatchString(me.ID.String()) || me.Username == "" || (me.Type != "BUSINESS" && me.Type != "MEDIA_CREATOR" && me.Type != "CREATOR") {
		return a, errors.New("Instagram Professional account required")
	}
	return domain.ConnectedAccount{Provider: "instagram", AuthType: domain.AccountAuthTypeOAuthToken, ProviderInstanceID: i.ID, InstanceURL: instagramGraph, RemoteAccountID: me.ID.String(), Username: me.Username, AccessToken: access, RefreshToken: refresh, AccessTokenExpiresAt: expiry}, nil
}

func (*InstagramProvider) ConnectAccount(context.Context, domain.CreateAccountInput, *domain.ProviderInstance) (domain.ConnectedAccount, error) {
	return domain.ConnectedAccount{}, errors.New("Instagram Login required")
}

func (*InstagramProvider) UploadMedia(context.Context, domain.SocialAccount, PublishAuth, io.Reader, string, string, string) (string, error) {
	return "", errors.New("Instagram requires a temporary image URL")
}

func (*InstagramProvider) GetMetrics(context.Context, domain.SocialAccount, PublishAuth, string) ([]EngagementMetric, error) {
	return nil, errors.New("Instagram metrics unsupported")
}

func (*InstagramProvider) GetAccountMetrics(context.Context, domain.SocialAccount, PublishAuth) ([]AccountMetric, error) {
	return nil, errors.New("Instagram metrics unsupported")
}

// Instagram feed photos cannot enforce a restricted audience.
func InstagramVisibilitySupported(visibility string) bool {
	return visibility == "" || visibility == domain.PostVisibilityPublic
}

func (p *InstagramProvider) Publish(ctx context.Context, a domain.SocialAccount, auth PublishAuth, r PublishRequest) (PublishResult, error) {
	var result PublishResult
	reject := func(err error) (PublishResult, error) { return result, &PublicationRejectedError{Err: err} }
	if !InstagramVisibilitySupported(r.Visibility) {
		return reject(errors.New("instagram_visibility_unsupported"))
	}
	if !instagramID.MatchString(a.RemoteAccountID) || auth.AccessToken == "" || len(r.MediaIDs) != 1 || utf8.RuneCountInString(r.Content) > 2200 {
		return reject(errors.New("invalid Instagram account, photo or caption"))
	}
	u, err := url.Parse(r.MediaIDs[0])
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return reject(errors.New("Instagram photo requires HTTPS URL"))
	}
	account := instagramAPI + "/" + a.RemoteAccountID
	var quota struct {
		Data []struct {
			Usage  *int `json:"quota_usage"`
			Config struct {
				Total int `json:"quota_total"`
			} `json:"config"`
		}
	}
	err = p.call(ctx, "GET", account+"/content_publishing_limit", auth.AccessToken, url.Values{"fields": {"quota_usage,config"}}, &quota)
	if err != nil {
		return reject(err)
	}
	if len(quota.Data) != 1 || quota.Data[0].Usage == nil || *quota.Data[0].Usage >= quota.Data[0].Config.Total {
		return reject(errors.New("Instagram publishing quota unavailable or exhausted"))
	}
	var container struct{ ID string }
	err = p.call(ctx, "POST", account+"/media", auth.AccessToken, url.Values{"image_url": {u.String()}, "caption": {r.Content}}, &container)
	if err != nil {
		return reject(err)
	}
	if !instagramID.MatchString(container.ID) {
		return reject(errors.New("invalid Instagram container ID"))
	}
	for attempt := 0; ; attempt++ {
		var status struct {
			Code string `json:"status_code"`
		}
		err = p.call(ctx, "GET", instagramAPI+"/"+container.ID, auth.AccessToken, url.Values{"fields": {"status_code"}}, &status)
		if err != nil {
			return reject(err)
		}
		if status.Code == "FINISHED" {
			break
		}
		if status.Code != "IN_PROGRESS" || attempt >= 4 {
			return reject(errors.New("Instagram photo container not ready"))
		}
		select {
		case <-ctx.Done():
			return reject(ctx.Err())
		case <-time.After(p.pollInterval):
		}
	}
	var media struct{ ID string }
	err = p.call(ctx, "POST", account+"/media_publish", auth.AccessToken, url.Values{"creation_id": {container.ID}}, &media)
	if err != nil {
		return result, err
	}
	if !instagramID.MatchString(media.ID) {
		return result, errors.New("invalid Instagram published media ID")
	}
	result.RemoteID = media.ID
	var details struct{ Permalink string }
	if err = p.call(ctx, "GET", instagramAPI+"/"+media.ID, auth.AccessToken, url.Values{"fields": {"permalink"}}, &details); err != nil {
		result.Metadata = map[string]string{"warning": "instagram_permalink_unavailable"}
		return result, nil
	}
	link, err := url.Parse(details.Permalink)
	if err != nil || link.Scheme != "https" || (link.Host != "www.instagram.com" && link.Host != "instagram.com") || link.User != nil {
		result.Metadata = map[string]string{"warning": "instagram_permalink_unavailable"}
		return result, nil
	}
	result.URL = details.Permalink
	return result, nil
}
