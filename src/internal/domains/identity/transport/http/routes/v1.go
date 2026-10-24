package routes

import (
	"drunk-order/internal/app"
	"drunk-order/internal/domains/identity/transport/http/handlers"

	"github.com/go-chi/chi/v5"
)

func V1(h *handlers.Handler) app.RouteRegistar {
	return func(r chi.Router) {
		r.Post("/register", h.Register)
	}
}
