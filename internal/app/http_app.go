package app

import (
	"context"
	"drunk-order/config"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Для мягкого прекращения работы
type Closer interface {
	Close(ctx context.Context)
}

type app struct {
	cfg        config.Config
	infra      *infrastructure
	container  *container
	httpServer *http.Server
}

func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	infra, err := newInfra(ctx, cfg)
	if err != nil {
		return fmt.Errorf("infra: %w", err)
	}
	// Подставляем свою реализацию логгера
	slog.SetDefault(infra.appLogger.Logger)

	router := baseRouter()

	container, err := newContainer(ctx, infra, router)
	if err != nil {
		return fmt.Errorf("container: %w", err)
	}
	container.buildDomains()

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
