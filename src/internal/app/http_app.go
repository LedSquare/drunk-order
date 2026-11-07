package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"drunk-order/config"
	identityErrors "drunk-order/internal/domains/identity/errors"
	pkgErrors "drunk-order/pkg/errors"
)

// Для мягкого прекращения работы
type Closer interface {
	Close(ctx context.Context)
}

type app struct {
	cfg        config.Config
	infra      *Infrastructure
	container  *container
	httpServer *http.Server
}

// domains - Добавление callback доменов
func Run(ctx context.Context, domains ...DomainFactory) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	// Реализация записи ошибок для API
	ew := pkgErrors.NewAPIErrorWriter(cfg.App)
	infra, err := newInfra(ctx, cfg, ew)
	if err != nil {
		return fmt.Errorf("infra: %w", err)
	}
	// Подставляем свою реализацию логгера
	slog.SetDefault(infra.AppLogger.Logger)

	router := baseRouter()

	container := newContainer(ctx, infra, router, domains...)
	if err := container.buildDomains(); err != nil {
		return fmt.Errorf("build domains: %w", err)
	}
	container.mountDomains()
	container.logRoutes()

	// Регистрация мапы с кодами ошибок
	pkgErrors.Register(cfg.App, identityErrors.GetDict())

	serv := newServer(cfg.HTTP, router)

	a := &app{
		cfg:        cfg,
		infra:      infra,
		container:  container,
		httpServer: serv,
	}

	return a.run(ctx)
}

func (a *app) run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		slog.Info("http server starting", "addr", fmt.Sprintf("%s:%d", a.cfg.HTTP.Host, a.cfg.HTTP.Port))
		if err := a.httpServer.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http server: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	case err := <-errCh:
		slog.Error("http server failed", "err", err)
	}

	return a.gracefulShutdown()
}

func (a *app) gracefulShutdown() error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var errs []error

	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		errs = append(errs, fmt.Errorf("http shutdown: %w", err))
	}

	if err := a.container.Close(); err != nil {
		errs = append(errs, fmt.Errorf("container shutdown: %w", err))
	}

	return errors.Join(errs...)
}
