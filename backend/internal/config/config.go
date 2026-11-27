// Package config loads typed configuration from environment variables.
// The app fails fast at startup if a required variable is missing.
package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env      string `env:"APP_ENV" envDefault:"development"`
	Port     int    `env:"PORT" envDefault:"8080"`
	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`

	// FrontendURL is where OAuth callbacks redirect back to.
	FrontendURL string `env:"FRONTEND_URL" envDefault:"http://localhost:3000"`

	DB DBConfig `envPrefix:"DB_"`
}

type DBConfig struct {
	URL             string        `env:"URL,required"`
	MaxOpenConns    int           `env:"MAX_OPEN_CONNS" envDefault:"20"`
	MaxIdleConns    int           `env:"MAX_IDLE_CONNS" envDefault:"5"`
	ConnMaxLifetime time.Duration `env:"CONN_MAX_LIFETIME" envDefault:"30m"`
	LogQueries      bool          `env:"LOG_QUERIES" envDefault:"false"`
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
