package telegram

// TelegramUser — идентичность, подтверждённая подписью id_token.
type TelegramUser struct {
	ProviderUserID string
	Name           string
	Username       string
	Phone          string
	Picture        string
}

type TelegramClaims struct {
	Sub               string `json:"sub"`
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
	PhoneNumber       string `json:"phone_number"`
	Picture           string `json:"picture"`
}
