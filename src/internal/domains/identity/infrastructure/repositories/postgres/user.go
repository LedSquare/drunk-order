package postgres

import (
	"drunk-order/internal/domains/identity/models"
	"drunk-order/internal/domains/identity/usecases/ports/repositories"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ repositories.UserRepository = (*User)(nil)

type User struct {
	pool *pgxpool.Conn
}

func (u *User) Save(user models.User) error {

}

func (u *User) Exists(userID string) (bool, error) {

}

func (u *User) FindByID(userID string) (*models.User, error) {

}
