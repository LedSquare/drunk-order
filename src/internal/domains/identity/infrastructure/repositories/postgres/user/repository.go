package user

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"drunk-order/internal/domains/identity/models"
	"drunk-order/internal/domains/identity/models/vo"
	"drunk-order/internal/domains/identity/usecases/ports/repositories"
	pgdb "drunk-order/pkg/db/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ repositories.UserRepository = (*User)(nil)

var UsersTable string = "users"

type User struct {
	pool *pgxpool.Pool
}

func NewUser(pool *pgxpool.Pool) *User {
	return &User{pool: pool}
}

func (r *User) Save(ctx context.Context, u *models.User) (*models.User, error) {
	ex := pgdb.Resolve(ctx, r.pool)
	ur := fromModel(u)
	slog.Info("user", ur)
	row := ex.QueryRow(ctx,
		`
		INSERT INTO users (id, name, role, password_hash, email, phone, verified_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			name          = EXCLUDED.name,
			role          = EXCLUDED.role,
			password_hash = EXCLUDED.password_hash,
			email         = EXCLUDED.email,
			phone         = EXCLUDED.phone,
			updated_at    = now(),
			verified_at   = EXCLUDED.verified_at
		RETURNING *;
		`,
		ur.ID,
		ur.Name,
		ur.Role,
		ur.PasswordHash,
		ur.Email,
		ur.Phone,
		ur.VerifiedAt,
	)

	err := ur.Scan(row)
	if err != nil {
		return nil, fmt.Errorf("user save: %w", err)
	}

	return ur.toModel(), nil
}

func (u *User) Exists(ctx context.Context, userID string) (bool, error) {
	return true, nil
}

func (u *User) FindByID(ctx context.Context, userID string) (*models.User, error) {
	ex := pgdb.Resolve(ctx, u.pool)
	var ur userRow
	row := ex.QueryRow(ctx,
		`
		SELECT id, name, role, password_hash, email, phone, created_at, updated_at, verified_at
		FROM users
		WHERE id = $1
		LIMIT 1;
		`,
		userID,
	)
	err := ur.Scan(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return ur.toModel(), nil
}

func (u *User) FindByEmail(ctx context.Context, e vo.Email) (*models.User, error) {
	ex := pgdb.Resolve(ctx, u.pool)
	var ur userRow
	row := ex.QueryRow(ctx,
		`
		SELECT *
		FROM users
		WHERE email = $1
		LIMIT 1;
		`,
		e.String(),
	)
	err := ur.Scan(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return ur.toModel(), nil
}

func (u *User) EmailIsVerified(ctx context.Context, email vo.Email) (bool, error) {
	ex := pgdb.Resolve(ctx, u.pool)
	var exists bool
	row := ex.QueryRow(ctx,
		`
		SELECT EXISTS (SELECT 1 FROM users WHERE email = $1 AND verified_at is not null) AS verified;
		`,
		email.String(),
	)
	if err := row.Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}
