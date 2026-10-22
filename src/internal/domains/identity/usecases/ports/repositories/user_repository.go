package repositories

import "drunk-order/internal/domains/identity/models"

type UserRepository interface {
	Save(user models.User) error
}
