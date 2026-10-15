package main

import (
	"context"
	"drunk-order/internal/app"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err := app.Run(ctx)
	if err != nil {
		slog.Error("app stopped with error", "err", err)
		os.Exit(1)
	}

	slog.Info("app stopped gracefully")
}
