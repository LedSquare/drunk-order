package app

import (
	"drunk-order/config"
	"net/http"
)

type App struct {
	cfg        config.Config
	httpServer *http.Server
}

func Run() {

}
