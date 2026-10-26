package config

import (
	"errors"
	"sync"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

var (
	once    sync.Once
	cfg     Config
	loadErr error
)

type Config struct {
	Telegram TelegramConfig `envPrefix:"TELEGRAM_"`
}

type TelegramConfig struct {
	SecretClientID string `env:"SECRET_CLIENT_ID" required:"true"`
	ClientID       string `env:"CLIENT_ID" required:"true"`
}

func Load() (Config, error) {
	once.Do(func() {
		var errs []error
		if err := godotenv.Load(".env"); err != nil {
			errs = append(errs, err)
		}
		if err := errors.Join(env.Parse(&cfg)); err != nil {
			errs = append(errs, err)
		}

		loadErr = errors.Join(errs...)
	})

	return cfg, loadErr
}
