package app

import (
	"context"
	"drunk-order/config"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type app struct {
	cfg        config.Config
	infra      infrastructure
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

	router := chi.NewRouter()

	server := newServer(cfg.HTTP, router)
}
