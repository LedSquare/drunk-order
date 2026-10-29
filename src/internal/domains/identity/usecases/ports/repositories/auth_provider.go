package repositories

import (
	"context"

	"drunk-order/internal/domains/identity/models"
)

type AuthProviderRepository interface {
	Save(ctx context.Context, authProvider *models.AuthProvider) (*models.AuthProvider, error)
	ExistsByProviderID(ctx context.Context, providerUserID string) (bool, error)
	FindByProviderUserID(ctx context.Context, providerUserID string) (*models.AuthProvider, error)
	FindByUserID(ctx context.Context, userID string) (*models.AuthProvider, error)
}
