package routes

import (
	"drunk-order/internal/app"
	"drunk-order/internal/domains/identity/transport/http/handlers"
	"github.com/go-chi/chi/v5"
)

type Deps struct {
	Auth *handlers.AuthHandler
}

// V1 отдаёт роуты домена. Роутер уже смонтирован app под /v1,
// поэтому пути здесь относительные.
func V1(d *Deps) app.RouteRegistrar {
	return func(r chi.Router) {
		r.Post("/register", d.Auth.Registration)

		r.Route("/auth", func(r chi.Router) {
			r.Get("/tg", d.Auth.GenerateTelegramAuthUrl)
			r.Get("/callback/tg", d.Auth.TelegramCallback)
			r.Post("/verify-code", d.Auth.VerifyCode)
		})
	}
}
