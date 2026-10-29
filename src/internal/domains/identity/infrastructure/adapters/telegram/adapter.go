package telegram

import (
	"context"
	"errors"
	"fmt"
	"time"

	"drunk-order/config"
	domaincfg "drunk-order/internal/domains/identity/config"
	"drunk-order/internal/domains/identity/usecases/ports/providers/telegram"
	"drunk-order/pkg/cache"
	"drunk-order/pkg/random"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// implements check
var _ telegram.Provider = (*Adapter)(nil)

var (
	ErrInvalidState         = errors.New("invalid or expired state")
	ErrCodeExchange         = errors.New("telegram code exchange failed")
	ErrTokenVerify          = errors.New("telegram id token verification failed")
	ErrMissVerifierCacheKey = errors.New("telegram adapter - miss key")
)

const (
	TelegramAuthURL = "https://oauth.telegram.org"

	providerCacheKey = "identity:oauth2_telegram_provider"
	providerCacheTTL = time.Hour

	stateCachePrefix = "identity:oauth2_state:"
	stateCacheTTL    = 5 * time.Minute

	verifierCachePrefix = "identity:oauth2_verifier:"
	verifierCacheTTL    = 5 * time.Minute
)

type Adapter struct {
	appCfg    config.AppConfig
	domainCfg domaincfg.Config
	cache     cache.Cache[string, any]
}

type telegramClaims struct {
	Sub               string `json:"sub"`
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
	PhoneNumber       string `json:"phone_number"`
	Picture           string `json:"picture"`
}

func NewAdapter(cfg config.AppConfig, dCfg domaincfg.Config, c cache.Cache[string, any]) *Adapter {
	return &Adapter{
		appCfg:    cfg,
		domainCfg: dCfg,
		cache:     c,
	}
}

func (a *Adapter) BuildAuthenticateURL(ctx context.Context) (string, error) {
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
	verifierCacheKey := verifierCachePrefix + state
	ok := a.cache.Set(ctx, verifierCacheKey, verifier, verifierCacheTTL)
	if !ok {
		return "", fmt.Errorf("failed to set verifier cache key: %s", verifierCacheKey)
	}

	return conf.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), nil
}

// Получает пользовательские claims
func (a *Adapter) GetUserFromClaims(ctx context.Context, p *telegram.CallbackParams) (*telegram.TelegramUser, error) {
	stateCacheKey := stateCachePrefix + p.State

	if !a.cache.Has(ctx, stateCacheKey) {
		return nil, ErrInvalidState
	}
	a.cache.Delete(ctx, stateCacheKey)

	provider, err := a.cachedProvider(ctx)
	if err != nil {
		return nil, err
	}

	conf := oauth2.Config{
		ClientID:     a.domainCfg.Telegram.ClientID,
		ClientSecret: a.domainCfg.Telegram.SecretClientID,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  a.appCfg.Host + "/v1/auth/callback/tg",
		Scopes:       []string{oidc.ScopeOpenID, "profile"},
	}

	verifierCacheKey := verifierCachePrefix + p.State
	val, ok := a.cache.Get(ctx, verifierCacheKey)
	if !ok {
		return nil, fmt.Errorf("%w: key: %s", ErrMissVerifierCacheKey, verifierCacheKey)
	}
	verifier, ok := val.(string)
	if !ok {
		return nil, fmt.Errorf("telegram adapter - undefined cache value:%v", verifier)
	}
	token, err := conf.Exchange(ctx, p.Code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCodeExchange, err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, ErrTokenVerify
	}

	idToken, err := provider.Verifier(&oidc.Config{ClientID: a.domainCfg.Telegram.ClientID}).
		Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrTokenVerify, err)
	}

	var claims telegramClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("%w: claims: %w", ErrTokenVerify, err)
	}

	return &telegram.TelegramUser{
		ProviderUserID: claims.Sub,
		Name:           claims.Name,
		Username:       claims.PreferredUsername,
		Phone:          claims.PhoneNumber,
	}, nil
}

func (a *Adapter) cachedProvider(ctx context.Context) (*oidc.Provider, error) {
	provider, ok, err := cache.GetTyped[*oidc.Provider](ctx, a.cache, providerCacheKey)
	if err != nil {
		return nil, err
	}
	if ok {
		return provider, nil
	}

	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	provider, err = oidc.NewProvider(ctx, TelegramAuthURL)
	if err != nil {
		return nil, fmt.Errorf("telegram oidc discovery: %w", err)
	}
	a.cache.Set(ctx, providerCacheKey, provider, providerCacheTTL)

	return provider, nil
}
