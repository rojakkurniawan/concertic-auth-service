package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type (
	// Config -.
	Config struct {
		App  app
		HTTP http
		Log  log
		PG   pg
		JWT  jwt
	}

	// App -.
	app struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
	}

	// HTTP -.
	http struct {
		Port            string        `env:"HTTP_PORT"             envDefault:"8080"`
		ReadTimeout     time.Duration `env:"HTTP_READ_TIMEOUT"     envDefault:"5s"`
		WriteTimeout    time.Duration `env:"HTTP_WRITE_TIMEOUT"    envDefault:"10s"`
		ShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"5s"`
	}

	// Log -.
	log struct {
		Level string `env:"LOG_LEVEL" envDefault:"info"`
	}

	// PG -.
	pg struct {
		URL          string        `env:"PG_URL,required"`
		PoolMax      int           `env:"PG_POOL_MAX"      envDefault:"5"`
		ConnAttempts int           `env:"PG_CONN_ATTEMPTS" envDefault:"10"`
		ConnTimeout  time.Duration `env:"PG_CONN_TIMEOUT"  envDefault:"1s"`
		Timezone     string        `env:"PG_TIMEZONE"      envDefault:"UTC"`
	}

	// JWT -.
	jwt struct {
		Secret      string        `env:"JWT_SECRET,required"`
		TokenExpiry time.Duration `env:"JWT_TOKEN_EXPIRY" envDefault:"24h"`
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
