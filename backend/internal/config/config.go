// Package config loads typed configuration from environment variables.
// The app fails fast at startup if a required variable is missing.
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env      string `env:"APP_ENV" envDefault:"development"`
	Port     int    `env:"PORT" envDefault:"8080"`
	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`

	// FrontendURL is the public origin users browse (Next.js). The Go API is
	// reached through it via the /api rewrite, so OAuth callbacks and invite
	// links are built from this URL.
	FrontendURL string `env:"FRONTEND_URL" envDefault:"http://localhost:3000"`

	DB      DBConfig      `envPrefix:"DB_"`
	Google  GoogleConfig  `envPrefix:"GOOGLE_"`
	Session SessionConfig `envPrefix:"SESSION_"`

	InvitationTTL time.Duration `env:"INVITATION_TTL" envDefault:"168h"`
}

type DBConfig struct {
	URL             string        `env:"URL,required"`
	MaxOpenConns    int           `env:"MAX_OPEN_CONNS" envDefault:"20"`
	MaxIdleConns    int           `env:"MAX_IDLE_CONNS" envDefault:"5"`
	ConnMaxLifetime time.Duration `env:"CONN_MAX_LIFETIME" envDefault:"30m"`
	LogQueries      bool          `env:"LOG_QUERIES" envDefault:"false"`
}

type GoogleConfig struct {
	ClientID     string `env:"CLIENT_ID"`
	ClientSecret string `env:"CLIENT_SECRET"`
	// Defaults to FRONTEND_URL + /api/auth/google/callback.
	RedirectURL string `env:"REDIRECT_URL"`
}

func (g GoogleConfig) Enabled() bool { return g.ClientID != "" && g.ClientSecret != "" }

type SessionConfig struct {
	CookieName string        `env:"COOKIE_NAME" envDefault:"session"`
	TTL        time.Duration `env:"TTL" envDefault:"720h"`
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	cfg.FrontendURL = strings.TrimRight(cfg.FrontendURL, "/")
	if cfg.Google.RedirectURL == "" {
		cfg.Google.RedirectURL = cfg.FrontendURL + "/api/auth/google/callback"
	}
	return cfg, nil
}
