package dto

// TelegramUser — ответ на успешный callback: данные из проверенного id_token.

type TelegramCallbackRequest struct {
	Code  string `json:"code" validate:"required"`
	State string `json:"state" validate:"required"`
}

type TelegramCallbackResponse struct {
	UserID string `json:"user_id"`
}
