package user

import (
	"context"
	"drunk-order/internal/app"
	"errors"
)

func Provider() app.DomainFactory {
	return func(ctx context.Context, infra *app.Infrastructure) (app.DomainContainer, error) {
		return nil, errors.New("not implemented")
	}
}
