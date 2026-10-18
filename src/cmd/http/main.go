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
	tmpLog := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err := app.Run(ctx)
	if err != nil {
		tmpLog.Error("app stopped with error", "err", err)
		os.Exit(1)
	}

	tmpLog.Info("app stopped gracefully")
	os.Exit(0)
}
