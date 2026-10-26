package app

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"drunk-order/pkg/logger"

	"github.com/go-chi/chi/v5"
)

type fakeDomain struct {
	name   string
	routes RouteRegistrar
}

func (f fakeDomain) Name() string                { return f.name }
func (f fakeDomain) Routes() RouteRegistrar      { return f.routes }
func (f fakeDomain) Close(context.Context) error { return nil }

func TestMountDomains(t *testing.T) {
	ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }

	infra := &Infrastructure{
		AppLogger: &logger.Logger{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))},
	}
	router := chi.NewRouter()

	c := newContainer(
		context.Background(),
		infra,
		router,
		func(context.Context, *Infrastructure) (DomainContainer, error) {
			return fakeDomain{
				name: "fake",
				routes: func(r chi.Router) {
					r.Get("/auth/tg", ok)
					r.Route("/users", func(r chi.Router) {
						r.Get("/{id}", ok)
					})
				},
			}, nil
		},
	)

	if err := c.buildDomains(); err != nil {
		t.Fatalf("buildDomains: %v", err)
	}
	c.mountDomains()
	c.logRoutes()

	cases := []struct {
		path string
		code int
	}{
		{"/v1/auth/tg", http.StatusOK},
		{"/v1/users/42", http.StatusOK},
		{"/auth/tg", http.StatusNotFound},
	}

	for _, k := range cases {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, k.path, nil))

		if rec.Code != k.code {
			t.Errorf("%s: code %d, want %d", k.path, rec.Code, k.code)
		}
	}
}
