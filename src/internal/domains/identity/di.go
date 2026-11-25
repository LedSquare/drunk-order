package identity

import (
	"context"
	"fmt"

	"drunk-order/internal/app"
	domaincfg "drunk-order/internal/domains/identity/config"
	"drunk-order/internal/domains/identity/infrastructure/adapters/telegram"
	"drunk-order/internal/domains/identity/infrastructure/adapters/verifycode"
	"drunk-order/internal/domains/identity/infrastructure/repositories/postgres/authproivder"
	"drunk-order/internal/domains/identity/infrastructure/repositories/postgres/user"
	"drunk-order/internal/domains/identity/transport/http/handlers"
	"drunk-order/internal/domains/identity/transport/http/routes"
	"drunk-order/internal/domains/identity/usecases"
	"drunk-order/pkg/cache"
	dbpostgres "drunk-order/pkg/db/postgres"
	pkgErrors "drunk-order/pkg/errors"
)

type IdentityContainer struct {
	authHandler *handlers.AuthHandler
}

func Provider(ctx context.Context, infra *app.Infrastructure) (app.DomainContainer, error) {
	cfg, err := domaincfg.Load()
	if err != nil {
		return nil, fmt.Errorf("identity config: %w", err)
	}

	//------------------
	// Создание репозиториев
	//------------------
	userRepo := user.NewUser(infra.Pgx)
	authProivderRepo := authprovider.NewAuthProvider(infra.Pgx)
	uow := dbpostgres.NewUoW(infra.Pgx)

	//------------------
	// Создание кэша
	//------------------
	c, err := cache.NewInMemory[string, any](infra.AppLogger.Logger)
	if err != nil {
		return nil, fmt.Errorf("cache: %w", err)
	}

	//------------------
	// Создание общих зависимостей для handlers
	//------------------
	vew := pkgErrors.NewPlaygroundValidationErrWriter()
	shared := handlers.NewSharedDeps(infra.ErrWriter, vew)

	//------------------
	// Создание usecases
	//------------------
	tp := telegram.NewAdapter(infra.Cfg.App, cfg, c)
	lcv := verifycode.NewLogAdapter()
	deps := &usecases.Deps{Cfg: infra.Cfg}
	authUC := usecases.NewAuth(tp, userRepo, authProivderRepo, uow, lcv, deps)

	return &IdentityContainer{
		authHandler: handlers.NewAuthHandler(shared, authUC),
	}, nil
}

func (c *IdentityContainer) Name() string { return "identity" }

func (c *IdentityContainer) Routes() app.RouteRegistrar {
	deps := &routes.Deps{
		Auth: c.authHandler,
	}
	return routes.V1(deps)
}

func (c *IdentityContainer) Close(ctx context.Context) error { return nil }
