package dto

// Default
type RegisterRequest struct {
	Email string `json:"email" validate:"required,email"`
	Pass  string `json:"pass" validate:"required,min=8,max=20"`
	Name  string `json:"name"`
}

type RegisterResponse struct {
	UserID string `json:"user_id"`
}
