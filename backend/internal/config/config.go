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
	Storage StorageConfig `envPrefix:"STORAGE_"`

	// ChatbotClassifier picks the AI that reads tenants' messages: "jev" or
	// "gemini". Empty takes whichever has a key, Jev first.
	ChatbotClassifier string   `env:"CHATBOT_CLASSIFIER"`
	Jev               AIConfig `envPrefix:"JEV_"`
	Gemini            AIConfig `envPrefix:"GEMINI_"`

	InvitationTTL time.Duration `env:"INVITATION_TTL" envDefault:"168h"`
}

// AIConfig is one AI provider's access. Model may be empty for its default.
type AIConfig struct {
	APIKey string `env:"API_KEY"`
	Model  string `env:"MODEL"`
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

// StorageConfig is the S3-compatible bucket, such as Cloudflare R2, that
// uploaded photos go to. All but the region are required to start.
type StorageConfig struct {
	S3Endpoint        string `env:"S3_ENDPOINT"`
	S3Region          string `env:"S3_REGION" envDefault:"auto"`
	S3Bucket          string `env:"S3_BUCKET"`
	S3AccessKeyID     string `env:"S3_ACCESS_KEY_ID"`
	S3SecretAccessKey string `env:"S3_SECRET_ACCESS_KEY"`
	S3PublicURL       string `env:"S3_PUBLIC_URL"`
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	cfg.FrontendURL = strings.TrimRight(cfg.FrontendURL, "/")
	switch cfg.ChatbotClassifier {
	case "":
		if cfg.Jev.APIKey != "" {
			cfg.ChatbotClassifier = "jev"
		} else if cfg.Gemini.APIKey != "" {
			cfg.ChatbotClassifier = "gemini"
		}
	case "jev", "gemini":
		if (cfg.ChatbotClassifier == "jev" && cfg.Jev.APIKey == "") || (cfg.ChatbotClassifier == "gemini" && cfg.Gemini.APIKey == "") {
			return Config{}, fmt.Errorf("load config: CHATBOT_CLASSIFIER=%s needs its API key", cfg.ChatbotClassifier)
		}
	default:
		return Config{}, fmt.Errorf("load config: CHATBOT_CLASSIFIER must be jev or gemini, got %q", cfg.ChatbotClassifier)
	}
	if cfg.Google.RedirectURL == "" {
		cfg.Google.RedirectURL = cfg.FrontendURL + "/api/auth/google/callback"
	}
	return cfg, nil
}
