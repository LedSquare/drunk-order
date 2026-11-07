package models

import (
	"time"

	"drunk-order/internal/domains/identity/models/vo"
)

type User struct {
	ID           string
	Name         vo.Nullable[vo.Name]
	Role         Role
	PasswordHash vo.Nullable[vo.PasswordHash]
	Email        vo.Nullable[vo.Email]
	Phone        vo.Nullable[vo.Phone]
	CreatedAt    time.Time
	UpdatedAt    time.Time
	VerifiedAt   *time.Time
	AuthProvider *AuthProvider
}

// Enum
type Role string

const (
	RoleUser = "user"
)

type AuthProvider struct {
	ID             string
	UserID         string
	Provider       Provider
	ProviderUserID string // external id (google, telegram)
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Enum
type Provider string

const (
	ProviderGoogle   Provider = "google"
	ProviderTelegram Provider = "telegram"
)

func (p Provider) String() string {
	switch p {
	case ProviderGoogle:
		return "google"
	case ProviderTelegram:
		return "telegram"
	default:
		return "unknown"
	}
}
