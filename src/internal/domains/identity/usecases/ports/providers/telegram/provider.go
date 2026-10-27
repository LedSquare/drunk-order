package telegram

import "context"

type Provider interface {
	BuildAuthenticateURL(ctx context.Context) (string, error)
	GetUserFromClaims(ctx context.Context, p *CallbackParams) (*TelegramUser, error)
}

type CallbackParams struct {
	Code  string
	State string
}

// TelegramUser — идентичность, подтверждённая подписью id_token.
type TelegramUser struct {
	ProviderUserID string
	Name           string
	Username       string
	Phone          string
	Picture        string
}
