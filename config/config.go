package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type (
	// Config
	Config struct {
		App     app
		HTTP    http
		Log     log
		PG      pg
		JWT     jwt
		Swagger swagger
	}

	// App
	app struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
	}

	// HTTP
	http struct {
		Port string `env:"HTTP_PORT" envDefault:"8080"`
	}

	// Log
	log struct {
		Level string `env:"LOG_LEVEL" envDefault:"info"`
	}

	// PG
	pg struct {
		URL      string `env:"PG_URL,required"`
		PoolMax  int    `env:"PG_POOL_MAX" envDefault:"5"`
		Timezone string `env:"PG_TIMEZONE" envDefault:"UTC"`
	}

	// JWT
	jwt struct {
		Secret      string        `env:"JWT_SECRET,required"`
		TokenExpiry time.Duration `env:"JWT_TOKEN_EXPIRY" envDefault:"24h"`
	}

	// Swagger
	swagger struct {
		Enabled bool `env:"SWAGGER_ENABLED" envDefault:"false"`
	}
)

// NewConfig returns app config.
func NewConfig() (*Config, error) {
	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
