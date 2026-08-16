// Package postgres implements postgres connection.
package postgres

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	_defaultMaxPoolSize  = 1
	_defaultConnAttempts = 10
	_defaultConnTimeout  = time.Second
	_defaultTimezone     = "UTC"
)

// Postgres
type Postgres struct {
	maxPoolSize  int
	connAttempts int
	connTimeout  time.Duration
	timezone     string

	Builder squirrel.StatementBuilderType
	Pool    *pgxpool.Pool
}

// New
func New(url string, opts ...Option) (*Postgres, error) {
	pg := &Postgres{
		maxPoolSize:  _defaultMaxPoolSize,
		connAttempts: _defaultConnAttempts,
		connTimeout:  _defaultConnTimeout,
		timezone:     _defaultTimezone,
	}

	// Custom options
	for _, opt := range opts {
		opt(pg)
	}

	if pg.maxPoolSize <= 0 || pg.maxPoolSize > math.MaxInt32 {
		return nil, fmt.Errorf("postgres - NewPostgres - invalid maximum pool size: %d", pg.maxPoolSize)
	}

	if pg.connAttempts <= 0 {
		return nil, fmt.Errorf("postgres - NewPostgres - connection attempts must be greater than zero")
	}

	if pg.connTimeout <= 0 {
		return nil, fmt.Errorf("postgres - NewPostgres - connection timeout must be greater than zero")
	}

	if pg.timezone == "" {
		return nil, fmt.Errorf("postgres - NewPostgres - timezone must not be empty")
	}

	scanLocation, err := time.LoadLocation(pg.timezone)
	if err != nil {
		return nil, fmt.Errorf("postgres - NewPostgres - time.LoadLocation: %w", err)
	}

	pg.Builder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

	poolConfig, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("postgres - NewPostgres - pgxpool.ParseConfig: %w", err)
	}

	poolConfig.MaxConns = int32(pg.maxPoolSize)

	if poolConfig.ConnConfig.RuntimeParams == nil {
		poolConfig.ConnConfig.RuntimeParams = make(map[string]string)
	}

	poolConfig.ConnConfig.RuntimeParams["timezone"] = pg.timezone

	poolConfig.AfterConnect = func(_ context.Context, conn *pgx.Conn) error {
		conn.TypeMap().RegisterType(&pgtype.Type{
			Name: "timestamptz",
			OID:  pgtype.TimestamptzOID,
			Codec: &pgtype.TimestamptzCodec{
				ScanLocation: scanLocation,
			},
		})

		return nil
	}

	var lastErr error

	for attempt := 1; attempt <= pg.connAttempts; attempt++ {
		pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
		if err == nil {
			err = pool.Ping(context.Background())
		}

		if err == nil {
			pg.Pool = pool

			return pg, nil
		}

		if pool != nil {
			pool.Close()
		}

		lastErr = err

		log.Printf("Postgres is trying to connect, attempts left: %d", pg.connAttempts-attempt)

		if attempt < pg.connAttempts {
			time.Sleep(pg.connTimeout)
		}
	}

	return nil, fmt.Errorf("postgres - NewPostgres - connAttempts == 0: %w", lastErr)
}

// Ping
func (p *Postgres) Ping(ctx context.Context) error {
	if p.Pool == nil {
		return fmt.Errorf("postgres - Ping - pool is nil")
	}

	if err := p.Pool.Ping(ctx); err != nil {
		return fmt.Errorf("postgres - Ping - p.Pool.Ping: %w", err)
	}

	return nil
}

// Close
func (p *Postgres) Close() {
	if p.Pool != nil {
		p.Pool.Close()
	}
}
