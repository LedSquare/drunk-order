package user

import (
	"time"

	"drunk-order/internal/domains/identity/models"
	"drunk-order/internal/domains/identity/models/vo"
	db "drunk-order/pkg/db/postgres"
	"github.com/jackc/pgx/v5/pgtype"
)

type userRow struct {
	ID           string
	Name         pgtype.Text
	Role         string
	PasswordHash pgtype.Text
	Email        pgtype.Text
	Phone        pgtype.Text
	CreatedAt    time.Time
	UpdatedAt    time.Time
	VerifiedAt   pgtype.Timestamptz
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
		VerifiedAt:   pgtype.Timestamptz{Time: u.VerifiedAt, Valid: !u.VerifiedAt.IsZero()},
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
		VerifiedAt:   ur.VerifiedAt.Time,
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
