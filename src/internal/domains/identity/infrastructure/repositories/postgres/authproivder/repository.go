package authprovider

import (
	"context"

	"drunk-order/internal/domains/identity/models"
	"drunk-order/internal/domains/identity/usecases/ports/repositories"
	pgdb "drunk-order/pkg/db/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ repositories.AuthProviderRepository = (*AuthProvider)(nil)

type AuthProvider struct {
	pool *pgxpool.Pool
}

func NewAuthProvider(pool *pgxpool.Pool) *AuthProvider {
	return &AuthProvider{pool: pool}
}

func (ap *AuthProvider) Save(ctx context.Context, authProvider *models.AuthProvider) (*models.AuthProvider, error) {
	ex := pgdb.Resolve(ctx, ap.pool)

	row := ex.QueryRow(ctx,
		`
		INSERT INTO auth_provders (id, user_id, provider_user_id, provider) 
		VALUES ($1::uuid, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET 
			user_id = EXCLUDED.name,
			provider_user_id = EXCLUDED.provider_user_id,
			provider = EXCLUDED.provider,
			updated_at = now()
		RETURNING *;
		`,
		authProvider.ID,
		authProvider.UserID,
		authProvider.ProviderUserID,
		authProvider.Provider,
	)
	err := row.Scan(&authProvider.ID,
		authProvider.UserID,
		authProvider.ProviderUserID,
		authProvider.Provider,
		authProvider.CreatedAt,
		authProvider.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return authProvider, nil
}

func (ap *AuthProvider) FindByProviderUserID(ctx context.Context, providerUserID string) (*models.AuthProvider, error) {
	ex := pgdb.Resolve(ctx, ap.pool)
	authProvider := &models.AuthProvider{}
	row := ex.QueryRow(ctx,
		`
		SELECT id, user_id, provider_user_id, provider, created_at, updated_at
		FROM auth_providers
		WHERE provider_user_id = $1;
		`,
		providerUserID,
	)
	err := row.Scan(
		&authProvider.ID,
		&authProvider.UserID,
		&authProvider.ProviderUserID,
		&authProvider.Provider,
		&authProvider.CreatedAt,
		&authProvider.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return authProvider, nil
}

func (ap *AuthProvider) ExistsByProviderID(ctx context.Context, providerUserID string) (bool, error) {
	ex := pgdb.Resolve(ctx, ap.pool)
	var exists bool
	row := ex.QueryRow(ctx,
		`
		SELECT EXISTS(
			SELECT 1 
			FROM auth_providers 
			WHERE provider_user_id = $1
		);
		`,
		providerUserID,
	)
	err := row.Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (ap *AuthProvider) FindByUserID(ctx context.Context, userID string) (*models.AuthProvider, error) {
	ex := pgdb.Resolve(ctx, ap.pool)
	authProvider := &models.AuthProvider{}
	row := ex.QueryRow(ctx,
		`
		SELECT id, user_id, provider_user_id, provider, created_at, updated_at
		FROM auth_providers
		WHERE user_id = $1;
		`,
		userID,
	)
	err := row.Scan(
		&authProvider.ID,
		&authProvider.UserID,
		&authProvider.ProviderUserID,
		&authProvider.Provider,
		&authProvider.CreatedAt,
		&authProvider.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return authProvider, nil
}
