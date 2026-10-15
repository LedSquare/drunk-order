package app

import (
	"context"

	"github.com/go-chi/chi/v5"
)

type container struct {
	ctx     context.Context
	infra   *infrastructure
	router  chi.Router
	domains []DomainContainer
}

type DomainContainer interface {
	Name() string
	Routes() RouteRegistar
}

// Функция для создания доменного контейнера
type DomainFactory func(
	ctx context.Context,
	infra *infrastructure,
) (DomainContainer, error)

type RouteRegistar = func(r chi.Router)

var domainFactory = []DomainFactory{
	// Добавлять колбэки сюда <-
	// userDomain.New
}

func newContainer(ctx context.Context, infra *infrastructure, r chi.Router) (*container, error) {
	c := &container{
		ctx:    ctx,
		infra:  infra,
		router: r,
	}

	return c, nil
}

func (c *container) buildDomains() error {
	return nil
}

func (c *container) Close() error {
	c.infra.pgx.Close()

	if err := c.infra.appLogger.Close(); err != nil {
		return err
	}

	return nil
}
