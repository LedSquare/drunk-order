package config

import (
	"sync"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	App      AppConfig    `envPrefix:"APP_"`
	Locale   LocaleConfig `envPrefix:"LOCALE_"`
	HTTP     HTTPConfig   `envPrefix:"HTTP_"`
	Database DBConfig     `envPrefix:"DB_"`
}

type AppConfig struct {
	Name     string `env:"NAME"     envDefault:"DrunkAndOrder"`
	Env      string `env:"ENV"      envDefault:"dev"`
	Debug    bool   `env:"DEBUG"    envDefault:"false"`
	LogLevel string `env:"LOG_LEVEL" envDefault:"debug"`
}

type LocaleConfig struct {
	Language string `env:"LANGUAGE" envDefault:"ru"`
	Timezone string `env:"TIMEZONE" envDefault:"Europe/Moscow"`
}

type HTTPConfig struct {
	Host         string        `env:"HOST"          envDefault:"0.0.0.0"`
	Port         int           `env:"PORT"          envDefault:"8080"`
	ReadTimeout  time.Duration `env:"READ_TIMEOUT"  envDefault:"5s"`
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" envDefault:"5s"`
	IdleTimeout  time.Duration `env:"IDLE_TIMEOUT"  envDefault:"10s"`
}

type DBConfig struct {
	Driver          string        `env:"DRIVER"            envDefault:"postgres"`
	Host            string        `env:"HOST"              envDefault:"localhost"`
	Port            int           `env:"PORT"              envDefault:"5432"`
	User            string        `env:"USER"              envDefault:"postgres"`
	Password        string        `env:"PASSWORD"`
	Name            string        `env:"NAME"              envDefault:"appdb"`
	SSLMode         string        `env:"SSLMODE"           envDefault:"disable"`
	MaxOpenConns    int           `env:"MAX_OPEN_CONNS"    envDefault:"25"`
	MaxIdleConns    int           `env:"MAX_IDLE_CONNS"    envDefault:"5"`
	ConnMaxLifetime time.Duration `env:"CONN_MAX_LIFETIME" envDefault:"5m"`
}

var (
	once    sync.Once
	cfg     Config
	loadErr error
)

func Load() (Config, error) {
	once.Do(func() {
		loadErr = env.Parse(cfg)
	})

	return cfg, nil
}
