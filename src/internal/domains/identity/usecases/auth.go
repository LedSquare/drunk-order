package usecases

import (
	"context"
	"drunk-order/config"
	domaincfg "drunk-order/internal/domains/identity/config"
	domainErrs "drunk-order/internal/domains/identity/infrastructure/errors"
	"drunk-order/internal/domains/identity/transport/http/dto"
	"drunk-order/internal/domains/identity/usecases/ports/providers/telegram"
	"drunk-order/pkg/cache"
	"drunk-order/pkg/random"
	"errors"
	"fmt"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	TelegramAuthURL = "https://oauth.telegram.org"

	providerCacheKey = "identity:oauth2_telegram_provider"
	providerCacheTTL = time.Hour

	stateCachePrefix = "identity:oauth2_state:"
	stateCacheTTL    = 5 * time.Minute
)

var (
	ErrInvalidState = errors.New("invalid or expired state")
	ErrCodeExchange = errors.New("telegram code exchange failed")
	ErrTokenVerify  = errors.New("telegram id token verification failed")
)

type Auth struct {
	appCfg    config.AppConfig
	domainCfg domaincfg.Config
	cache     cache.Cache[string, any]
}

func NewAuth(cfg config.AppConfig, dcfg domaincfg.Config, c cache.Cache[string, any]) *Auth {
	return &Auth{
		appCfg:    cfg,
		domainCfg: dcfg,
		cache:     c,
	}
}

// Генерация URL для авторизации в telegram
func (a *Auth) GenerateTelegramAuthUrl(ctx context.Context) (string, error) {
	provider, err := a.cachedProvider(ctx)
	if err != nil {
		return "", err
	}

	state, err := random.String(24)
	if err != nil {
		return "", err
	}
	stateCacheKey := stateCachePrefix + state
	if ok := a.cache.Set(ctx, stateCacheKey, state, stateCacheTTL); !ok {
		return "", fmt.Errorf("failed to set state cache key: %s", stateCacheKey)
	}

	conf := oauth2.Config{
		ClientID:     a.domainCfg.Telegram.ClientID,
		ClientSecret: a.domainCfg.Telegram.SecretClientID,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  a.appCfg.Host + "/v1/auth/callback/tg",
		Scopes:       []string{oidc.ScopeOpenID, "profile"},
	}

	verifier := oauth2.GenerateVerifier()

	return conf.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), nil
}

// HandleTelegramCallback проверяет state, обменивает код на токены,
// проверяет подпись id_token и возвращает подтверждённую идентичность.
func (a *Auth) HandleTelegramCallback(ctx context.Context, tcr *dto.TelegramCallbackRequest) (*telegram.TelegramUser, error) {
	stateCacheKey := stateCachePrefix + tcr.State

	if !a.cache.Has(ctx, stateCacheKey) {
		return nil, domainErrs.New(ErrInvalidState, "", 400, nil, nil)
	}
	a.cache.Delete(ctx, stateCacheKey)

	provider, err := a.cachedProvider(ctx)
	if err != nil {
		return nil, domainErrs.New(err, "", 400, nil, nil)
	}

	conf := oauth2.Config{
		ClientID:     a.domainCfg.Telegram.ClientID,
		ClientSecret: a.domainCfg.Telegram.SecretClientID,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  a.appCfg.Host + "/v1/auth/callback/tg",
		Scopes:       []string{oidc.ScopeOpenID, "profile"},
	}

	token, err := conf.Exchange(ctx, tcr.Code)
	if err != nil {
		return nil, domainErrs.New(
			fmt.Errorf("%w: %v",
				ErrCodeExchange,
				err,
			), "", 400, nil, nil)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, domainErrs.New(ErrTokenVerify, "", 400, nil, nil)
	}

	idToken, err := provider.Verifier(&oidc.Config{ClientID: a.domainCfg.Telegram.ClientID}).
		Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenVerify, err)
	}

	var claims telegram.TelegramClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("%w: claims: %v", ErrTokenVerify, err)
	}

	return &telegram.TelegramUser{
		ProviderUserID: claims.Sub,
		Name:           claims.Name,
		Username:       claims.PreferredUsername,
		Phone:          claims.PhoneNumber,
		Picture:        claims.Picture,
	}, nil
}

// cachedProvider отдаёт провайдера из кеша, запрашивая discovery при промахе.
func (a *Auth) cachedProvider(ctx context.Context) (*oidc.Provider, error) {
	cacheVal, ok := a.cache.Get(ctx, providerCacheKey)
	if !ok {
		provider, err := oidc.NewProvider(ctx, TelegramAuthURL)
		if err != nil {
			return nil, fmt.Errorf("telegram oidc discovery: %w", err)
		}
		a.cache.Set(ctx, providerCacheKey, provider, providerCacheTTL)

		return provider, nil
	}

	provider, castOk := cacheVal.(*oidc.Provider)
	if !castOk {
		return nil, fmt.Errorf("provider cache value is not of type *oidc.Provider")
	}

	return provider, nil
}
