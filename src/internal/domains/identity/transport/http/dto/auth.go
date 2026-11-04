package dto

// ------
// Телеграм авторизация
// ------
type TelegramCallbackRequest struct {
	Code  string `json:"code" validate:"required"`
	State string `json:"state" validate:"required"`
}

type TelegramCallbackResponse struct {
	UserID string `json:"user_id"`
}

// ------
// Регистрация
// ------
type RegisterRequest struct {
	Email string `json:"email" validate:"required,email"`
	Pass  string `json:"pass" validate:"required,min=8,max=20"`
	Name  string `json:"name"`
}

type RegisterResponse struct {
	UserID string `json:"user_id"`
}
