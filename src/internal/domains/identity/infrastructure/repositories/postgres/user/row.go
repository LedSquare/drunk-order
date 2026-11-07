package user

import (
	"database/sql"
	"time"

	"drunk-order/internal/domains/identity/models"
	"drunk-order/internal/domains/identity/models/vo"
	"drunk-order/pkg/db"
)

type userRow struct {
	ID           string
	Name         sql.NullString
	Role         string
	PasswordHash sql.NullString
	Email        sql.NullString
	Phone        sql.NullString
	CreatedAt    time.Time
	UpdatedAt    time.Time
	VerifiedAt   *time.Time
}

func fromModel(u *models.User) *userRow {
	return &userRow{
		ID:           u.ID,
		Name:         db.ToNullString(u.Name.String()),
		Role:         string(u.Role),
		PasswordHash: db.ToNullString(u.PasswordHash.String()),
		Email:        db.ToNullString(u.Email.String()),
		Phone:        db.ToNullString(u.Phone.String()),
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
		VerifiedAt:   u.VerifiedAt,
	}
}

func (ur *userRow) toModel() *models.User {
	return &models.User{
		ID:           ur.ID,
		Name:         vo.New(vo.Name(db.FromNullString(ur.Name))),
		Role:         models.Role(ur.Role),
		PasswordHash: vo.New(*vo.PasswordFromDB(db.FromNullString(ur.PasswordHash))),
		Email:        vo.New(vo.NewEmailVOFromDB(db.FromNullString(ur.Email))),
		Phone:        vo.New(vo.NewPhoneFromDB(db.FromNullString(ur.Phone))),
		CreatedAt:    ur.CreatedAt,
		UpdatedAt:    ur.UpdatedAt,
		VerifiedAt:   ur.VerifiedAt,
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (ur *userRow) Scan(scanner rowScanner) error {
	return scanner.Scan(
		&ur.ID,
		&ur.Name,
		&ur.Role,
		&ur.PasswordHash,
		&ur.Email,
		&ur.Phone,
		&ur.CreatedAt,
		&ur.UpdatedAt,
		&ur.VerifiedAt,
	)
}
