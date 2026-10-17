package app

import (
	"context"
	"drunk-order/config"
	"drunk-order/pkg/logger"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultDriver = "postgres"
)

type infrastructure struct {
	// db     *sql.DB
	pgx       *pgxpool.Pool
	appLogger *logger.Logger
	cfg       config.Config
}

func newInfra(ctx context.Context, cfg config.Config) (*infrastructure, error) {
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

	return &infrastructure{
		pgx:       pool,
		appLogger: l,
		cfg:       cfg,
	}, nil
}
