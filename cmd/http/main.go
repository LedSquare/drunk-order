package main

import (
	"log/slog"
	"os"
)

func main() {
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{})
	l := slog.New(h)
	slog.SetDefault(l)
}
