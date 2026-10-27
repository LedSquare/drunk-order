package identity

import (
	"context"
	"fmt"

	"drunk-order/internal/app"
	domaincfg "drunk-order/internal/domains/identity/config"
	"drunk-order/internal/domains/identity/transport/http/handlers"
	"drunk-order/internal/domains/identity/transport/http/routes"
	"drunk-order/internal/domains/identity/usecases"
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
	// Создание общих зависимостей для handlers
	//------------------
	vew := pkgErrors.NewPlaygroundValidationErrWriter()
	shared := handlers.NewSharedDeps(infra.ErrWriter, vew)

	//------------------
	// Создание usecases
	//------------------
	authUC := usecases.NewAuth(infra.Cfg.App, cfg, infra.Cache)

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
