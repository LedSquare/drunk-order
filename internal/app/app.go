package app

import (
	"drunk-order/internal/config"
	"net/http"
)

type App struct {
	cfg        config.Config
	httpServer *http.Server
}
