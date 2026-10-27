package repositories

import "drunk-order/internal/domains/identity/models"

type UserRepository interface {
	Save(user models.User) error
	Exists(userID string) (bool, error)
	FindByID(userID string) (*models.User, error)
}

type AuthProviderRepository interface {
	Save(authProvider *models.AuthProvider) error
	ExistsByProvider(providerUserID string) (bool, error)
	FindByUserID(userID string) (*models.AuthProvider, error)
}
