package app

import (
	"net/http"

	"drunk-order/pkg/respond"
	"github.com/go-chi/chi/v5"
)

func baseRouter() chi.Router {
	r := chi.NewRouter()

	r.Use(realIPMiddleware)
	r.Use(requestIDMiddleware)
	r.Use(loggerMiddleware(nil))
	r.Use(recoverMiddleware)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		respond.OK(w, respond.M{"status": "ok", "ip": r.Context().Value(CtxKeyRealIP{})})
	})

	return r
}
