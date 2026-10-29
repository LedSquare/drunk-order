package app

import (
	"context"
	"fmt"

	"drunk-order/config"
	"drunk-order/pkg/cache"
	pkgErrors "drunk-order/pkg/errors"
	"drunk-order/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultDriver = "postgres"
)

type Infrastructure struct {
	// db     *sql.DB
	Pgx       *pgxpool.Pool
	AppLogger *logger.Logger
	Cfg       config.Config
	ErrWriter pkgErrors.ErrorWriter
	Cache     cache.Cache[string, any]
}

func newInfra(ctx context.Context, cfg config.Config, ew pkgErrors.ErrorWriter) (*Infrastructure, error) {
	if cfg.Database.Driver != defaultDriver {
		return nil, fmt.Errorf("unsupported driver: %s", cfg.Database.Driver)
	}

	pool, err := pgxpool.New(ctx, cfg.Database.PgsqlDSN())
	if err != nil {
		return nil, err
	}

	lCfg, err := logger.NewConfig(
		cfg.Log.LogLevel,
		cfg.Log.Format,
		cfg.Log.Source,
		cfg.Log.Channel,
		cfg.Log.ErrorChannel,
	)
	if err != nil {
		return nil, err
	}

	l, err := logger.NewLogger(*lCfg)
	if err != nil {
		return nil, err
	}

	c, err := cache.NewInMemory[string, any](l.Logger)
	if err != nil {
		return nil, err
	}

	return &Infrastructure{
		Pgx:       pool,
		AppLogger: l,
		Cfg:       cfg,
		ErrWriter: ew,
		Cache:     c,
	}, nil
}
