package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type (
	// Config contains the application's runtime configuration.
	Config struct {
		App          app
		HTTP         http
		Log          log
		PG           pg
		JWT          jwt
		RefreshToken refreshToken
		Metrics      metrics
		Swagger      swagger
	}

	app struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
	}

	http struct {
		Port string `env:"HTTP_PORT" envDefault:"8080"`
	}

	log struct {
		Level string `env:"LOG_LEVEL" envDefault:"info"`
	}

	pg struct {
		URL      string `env:"PG_URL,required"`
		PoolMax  int    `env:"PG_POOL_MAX" envDefault:"5"`
		Timezone string `env:"PG_TIMEZONE" envDefault:"UTC"`
	}

	jwt struct {
		PrivateKeyPath string        `env:"JWT_PRIVATE_KEY_PATH,required"`
		PublicKeyPath  string        `env:"JWT_PUBLIC_KEY_PATH,required"`
		KeyID          string        `env:"JWT_KEY_ID,required"`
		Issuer         string        `env:"JWT_ISSUER,required"`
		Audience       string        `env:"JWT_AUDIENCE,required"`
		TokenExpiry    time.Duration `env:"JWT_TOKEN_EXPIRY" envDefault:"15m"`
	}

	refreshToken struct {
		Expiry time.Duration `env:"REFRESH_TOKEN_EXPIRY" envDefault:"168h"`
	}

	metrics struct {
		Enabled bool `env:"METRICS_ENABLED" envDefault:"true"`
	}

	swagger struct {
		Enabled bool `env:"SWAGGER_ENABLED" envDefault:"false"`
	}
)

// NewConfig loads the application configuration from environment variables.
func NewConfig() (*Config, error) {
	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config.NewConfig: env.Parse: %w", err)
	}

	return cfg, nil
}
