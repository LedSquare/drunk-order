package config

import (
	"errors"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

var (
	EnvDev  = "dev"
	EnvProd = "production"
)

type Config struct {
	App              AppConfig    `envPrefix:"APP_"`
	Log              LogConfig    `envPrefix:"LOG_"`
	Locale           LocaleConfig `envPrefix:"LOCALE_"`
	HTTP             HTTPConfig   `envPrefix:"HTTP_"`
	Database         DBConfig     `envPrefix:"DB_"`
	CloseAppTimeoutS int          `env:"CLOSE_APP_TIMEOUT_S" envDefault:"15"`
}

type AppConfig struct {
	Name  string `env:"NAME"     envDefault:"DrunkAndOrder"`
	Env   string `env:"ENV"      envDefault:"dev"`
	Debug bool   `env:"DEBUG"    envDefault:"false"`
	Host  string `env:"HOST"     envDefault:"http://localhost"`
}

type LogConfig struct {
	LogLevel     string `env:"LEVEL" envDefault:"debug"`
	Channel      string `env:"CHANNEL" envDefault:"stdout"`
	ErrorChannel string `env:"ERROR_CHANNEL" envDefault:"stderr"`
	Source       bool   `env:"SOURCE" envDefault:"false"`
	Format       string `env:"FORMAT" envDefault:"text"`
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
	Host            string        `env:"HOST"              envDefault:"db"`
	Port            int           `env:"PORT"              envDefault:"5432"`
	User            string        `env:"USER"              envDefault:"postgres"`
	Password        string        `env:"PASS"              envDefault:"drunkpass"`
	Name            string        `env:"NAME"              envDefault:"drunkdb"`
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

func (c DBConfig) PgsqlDSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   c.Host + ":" + strconv.Itoa(c.Port),
		Path:   "/" + c.Name,
	}

	q := u.Query()
	q.Set("sslmode", c.SSLMode)
	u.RawQuery = q.Encode()

	return u.String()
}
