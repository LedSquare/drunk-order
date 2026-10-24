package app

import (
	"context"
	"errors"
	"time"

	"github.com/go-chi/chi/v5"
)

type container struct {
	ctx     context.Context
	infra   *Infrastructure
	router  chi.Router
	domains []DomainContainer
}

type DomainContainer interface {
	Name() string
	Routes() RouteRegistar
	Provider() DomainFactory
	// Мягкое прекращение работы
	Close(ctx context.Context) error
}

// Функция для создания доменного контейнера
type DomainFactory func(
	ctx context.Context,
	infra *Infrastructure,
) (DomainContainer, error)

type RouteRegistar = func(r chi.Router)

var domainFactory = []DomainFactory{
	// Добавлять колбэки сюда <-
	// userDomain.Provider()
}

func newContainer(ctx context.Context, infra *Infrastructure, r chi.Router) (*container, error) {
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
	var errs []error
	if err := c.closeDomains(); err != nil {
		errs = append(errs, err)
	}

	c.infra.Pgx.Close()

	if err := c.infra.AppLogger.Close(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

func (c *container) closeDomains() error {
	if len(c.domains) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(
		c.ctx,
		time.Duration(c.infra.Cfg.CloseAppTimeoutS)*time.Second,
	)
	defer cancel()

	var errs []error
	for _, dc := range c.domains {
		if err := dc.Close(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
