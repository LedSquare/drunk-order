package app

import (
	"github.com/go-chi/chi/v5"
)

func baseRouter() chi.Router {
	r := chi.NewRouter()

	r.Use(requestIDMiddleware)
	r.Use(loggerMiddleware(nil))
	r.Use(recoverMiddleware)

	return r
}
