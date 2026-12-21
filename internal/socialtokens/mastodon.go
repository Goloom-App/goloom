package socialtokens

import (
	"context"
	"errors"
	"time"

	"git.f4mily.net/goloom/internal/domain"
	"git.f4mily.net/goloom/internal/provider"
	"git.f4mily.net/goloom/internal/store"
)

// EnsureMastodonFresh refreshes Mastodon and Instagram credentials approaching expiry.
func EnsureMastodonFresh(ctx context.Context, s store.Store, providers *provider.Registry, account domain.SocialAccount) (domain.SocialAccount, error) {
	instagram := account.Provider == "instagram"
	if !instagram && account.Provider != "mastodon" {
		return account, nil
	}
	if account.ProviderInstanceID == "" || account.AccessTokenExpiresAt == nil {
		return account, nil
	}
	remaining := time.Until(*account.AccessTokenExpiresAt)
	window := 2 * time.Minute
	if instagram {
		window = 7 * 24 * time.Hour
		if remaining <= 0 {
			return account, errors.New("Instagram authorization expired; reconnect account")
		}
	}
	if remaining > window {
		return account, nil
	}
	decrypt := s.DecryptRefreshToken
	if instagram {
		decrypt = s.DecryptAccessToken
	}
	refreshPlain, err := decrypt(account)
	if instagram && (err != nil || refreshPlain == "") {
		return account, errors.New("Instagram access token unavailable; reconnect account")
	}
	if err != nil || refreshPlain == "" {
		return account, nil
	}
	pImpl, ok := providers.Get(account.Provider)
	if !ok {
		return account, nil
	}
	refresher, ok := pImpl.(provider.OAuthTokenRefresher)
	if !ok {
		return account, nil
	}
	instance, err := s.GetProviderInstanceByID(ctx, account.ProviderInstanceID)
	if err != nil {
		return account, err
	}
	clientSecret, err := s.DecryptProviderInstanceClientSecret(instance)
	if err != nil || clientSecret == "" {
		return account, err
	}
	access, newRefresh, exp, err := refresher.RefreshAccessToken(ctx, instance, clientSecret, refreshPlain)
	if err != nil {
		return account, err
	}
	rt := newRefresh
	if rt == "" && !instagram {
		rt = refreshPlain
	}
	if err := s.UpdateSocialAccountTokens(ctx, account.ID, access, rt, exp, account.AccessTokenCiphertext); err != nil {
		return account, err
	}
	return s.GetAccountByID(ctx, account.ID)
}
