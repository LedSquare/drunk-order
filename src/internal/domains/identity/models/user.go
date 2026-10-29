package models

import (
	"time"

	"drunk-order/internal/domains/identity/models/vo"
)

// Роли пользователя. role в схеме NOT NULL, поэтому значение обязательно.
const (
	RoleUser = "user"
)

type User struct {
	ID           string
	Name         string
	Role         string
	PasswordHash *vo.PasswordHash
	Email        vo.Login
	Phone        vo.Login
	CreatedAt    time.Time
	UpdatedAt    time.Time
	AuthProvider *AuthProvider
}

// Enum
type Provider string

const (
	ProviderGoogle   Provider = "google"
	ProviderTelegram Provider = "telegram"
)

type AuthProvider struct {
	ID             string
	UserID         string
	Provider       Provider
	ProviderUserID string // external id (google, telegram)
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
