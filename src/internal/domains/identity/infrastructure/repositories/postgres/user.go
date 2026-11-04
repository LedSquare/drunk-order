package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"drunk-order/internal/domains/identity/models"
	"drunk-order/internal/domains/identity/models/vo"
	"drunk-order/internal/domains/identity/usecases/ports/repositories"
	"drunk-order/pkg/db"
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

func (r *User) Save(ctx context.Context, user *models.User) (*models.User, error) {
	ex := pgdb.Resolve(ctx, r.pool)

	row := ex.QueryRow(ctx,
		`
		INSERT INTO users (id, name, role, password_hash, email, phone)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET
			name          = EXCLUDED.name,
			role          = EXCLUDED.role,
			password_hash = EXCLUDED.password_hash,
			email         = EXCLUDED.email,
			phone         = EXCLUDED.phone,
			updated_at    = now()
		RETURNING *;
		`,
		user.ID,
		db.NullIfEmpty(user.Name),
		db.NullIfEmpty(user.Role),
		passwordArg(user.PasswordHash),
		loginArg(user.Email),
		loginArg(user.Phone),
	)

	saved, err := scanUser(row)
	if err != nil {
		return nil, fmt.Errorf("user save: %w", err)
	}

	return saved, nil
}

func (u *User) Exists(ctx context.Context, userID string) (bool, error) {
	return true, nil
}

func (u *User) FindByID(ctx context.Context, userID string) (*models.User, error) {
	ex := pgdb.Resolve(ctx, u.pool)
	row := ex.QueryRow(ctx,
		`
		SELECT id, name, role, password_hash, email, phone, created_at, updated_at, verified_at
		FROM users
		WHERE id = $1
		LIMIT 1;
		`,
		userID,
	)
	user, err := scanUser(row)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *User) EmailIsVerified(ctx context.Context, email vo.Login) (bool, error) {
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

// scanUser разбирает строку users в доменную модель.
// NULL в nullable-колонках даёт nil-указатель, ненулевое значение
// разворачивается в VO через его sql.Scanner.
func scanUser(row pgx.Row) (*models.User, error) {
	var (
		id           string
		name         sql.NullString
		role         string
		passwordHash *vo.PasswordHash
		email        *vo.Email
		phone        *vo.Phone
		createdAt    time.Time
		updatedAt    time.Time
		verifiedAt   time.Time
	)

	err := row.Scan(&id, &name, &role, &passwordHash, &email, &phone, &createdAt, &updatedAt, &verifiedAt)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:           id,
		Name:         name.String,
		Role:         role,
		PasswordHash: passwordHash,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
		VerifiedAt:   verifiedAt,
	}

	if email != nil {
		user.Email = *email
	}
	if phone != nil {
		user.Phone = *phone
	}

	return user, nil
}

// passwordArg отдаёт nil для NULL: password_hash в схеме nullable
// (у пользователей из telegram пароля нет).
func passwordArg(p *vo.PasswordHash) *string {
	if p == nil {
		return nil
	}

	s := p.String()

	return &s
}

// loginArg отдаёт nil для NULL: email и phone в схеме nullable.
func loginArg(l vo.Login) *string {
	if l == nil {
		return nil
	}

	s := l.String()

	return &s
}
