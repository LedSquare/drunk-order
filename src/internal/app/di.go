package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// apiVersion — версия API, под которой app монтирует роуты всех доменов.
// Префикс задаётся здесь, домены отдают относительные пути.
const apiVersion = "/v1"

type container struct {
	ctx       context.Context
	infra     *Infrastructure
	router    chi.Router
	factories []DomainFactory
	domains   []DomainContainer
}

type DomainContainer interface {
	Name() string
	// Routes отдаёт регистратор роутов. App вызовет его с роутером,
	// который уже смонтирован под apiVersion.
	Routes() RouteRegistrar
	// Мягкое прекращение работы
	Close(ctx context.Context) error
}

// RouteRegistrar — роуты домена на стандартном chi.
type RouteRegistrar func(r chi.Router)

// Функция для создания доменного контейнера
type DomainFactory func(
	ctx context.Context,
	infra *Infrastructure,
) (DomainContainer, error)

func newContainer(
	ctx context.Context,
	infra *Infrastructure,
	r chi.Router,
	factories ...DomainFactory,
) *container {
	return &container{
		ctx:       ctx,
		infra:     infra,
		router:    r,
		factories: factories,
	}
}

func (c *container) buildDomains() error {
	for i, newDomain := range c.factories {
		dc, err := newDomain(c.ctx, c.infra)
		if err != nil {
			return fmt.Errorf("domain #%d: %w", i, err)
		}

		c.domains = append(c.domains, dc)
	}

	return nil
}

func (c *container) mountDomains() {
	c.router.Route(apiVersion, func(v1 chi.Router) {
		for _, dc := range c.domains {
			dc.Routes()(v1)

			c.infra.AppLogger.Info("domain mounted", "name", dc.Name())
		}
	})
}

// logRoutes печатает итоговое дерево роутов из chi — дешевле, чем
// искать опечатку в пути по 404 в проде.
func (c *container) logRoutes() {
	_ = chi.Walk(
		c.router,
		func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
			c.infra.AppLogger.Debug("route", "method", method, "path", route)
			return nil
		},
	)
}

func (c *container) Close() error {
	var errs []error
	if err := c.closeDomains(); err != nil {
		errs = append(errs, err)
	}

	c.infra.Pgx.Close()
	c.infra.Cache.Close()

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
