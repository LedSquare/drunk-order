package repositories

import (
	"context"

	"drunk-order/internal/domains/identity/models"
	"drunk-order/internal/domains/identity/models/vo"
)

type UserRepository interface {
	Save(ctx context.Context, user *models.User) (*models.User, error)
	Exists(ctx context.Context, userID string) (bool, error)
	FindByID(ctx context.Context, userID string) (*models.User, error)
	FindByEmail(ctx context.Context, email vo.Email) (*models.User, error)
	EmailIsVerified(ctx context.Context, email vo.Email) (bool, error)
}
