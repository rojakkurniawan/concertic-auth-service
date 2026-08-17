package postgres

import "time"

// Option configures a Postgres connection pool.
type Option func(*Postgres)

// MaxPoolSize sets the maximum number of connections in the pool.
func MaxPoolSize(size int) Option {
	return func(c *Postgres) {
		c.maxPoolSize = size
	}
}

// ConnAttempts sets the maximum number of PostgreSQL connection attempts.
func ConnAttempts(attempts int) Option {
	return func(c *Postgres) {
		c.connAttempts = attempts
	}
}

// ConnTimeout sets the delay between PostgreSQL connection attempts.
func ConnTimeout(timeout time.Duration) Option {
	return func(c *Postgres) {
		c.connTimeout = timeout
	}
}

// Timezone sets the PostgreSQL session timezone and timestamp scan location.
func Timezone(timezone string) Option {
	return func(c *Postgres) {
		c.timezone = timezone
	}
}
