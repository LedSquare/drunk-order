package app

import (
	"drunk-order/config"

	"github.com/go-chi/chi/v5"
)

func NewRouter(cfg config.Config) chi.Router {
	return chi.NewRouter()
}
