package user

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/postgres"
)

// Repo implements user persistence using PostgreSQL.
type Repo struct {
	*postgres.Postgres
}

// New creates a user repository backed by a PostgreSQL connection pool.
func New(pg *postgres.Postgres) repo.UserRepo {
	return &Repo{pg}
}

// Store persists a new user and reports duplicate identity fields as ErrUserAlreadyExists.
func (r *Repo) Store(ctx context.Context, user *entity.User) error {
	query, args, err := r.Builder.
		Insert("users").
		Columns(
			"id",
			"username",
			"email",
			"password_hash",
			"role",
			"created_at",
			"updated_at",
		).
		Values(
			user.ID,
			user.Username,
			user.Email,
			user.PasswordHash,
			user.Role,
			user.CreatedAt,
			user.UpdatedAt,
		).
		ToSql()
	if err != nil {
		return fmt.Errorf("user.Repo.Store: r.Builder.Insert.ToSql: %w", err)
	}

	_, err = r.Pool.Exec(ctx, query, args...)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return entity.ErrUserAlreadyExists
		}

		return fmt.Errorf("user.Repo.Store: r.Pool.Exec: %w", err)
	}

	return nil
}

// GetByID returns a user matching the provided ID.
func (r *Repo) GetByID(ctx context.Context, id string) (entity.User, error) {
	return r.getUser(ctx, "id", id)
}

// GetByEmail returns a user matching the provided email address.
func (r *Repo) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	return r.getUser(ctx, "email", email)
}

func (r *Repo) getUser(ctx context.Context, column, value string) (entity.User, error) {
	query, args, err := r.Builder.
		Select(
			"id",
			"username",
			"email",
			"password_hash",
			"role",
			"created_at",
			"updated_at",
		).
		From("users").
		Where(sq.Eq{column: value}).
		ToSql()
	if err != nil {
		return entity.User{}, fmt.Errorf("user.Repo.getUser: r.Builder.Select.ToSql: %w", err)
	}

	var user entity.User

	err = r.Pool.QueryRow(ctx, query, args...).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, entity.ErrUserNotFound
		}

		return entity.User{}, fmt.Errorf("user.Repo.getUser: r.Pool.QueryRow.Scan: %w", err)
	}

	return user, nil
}
