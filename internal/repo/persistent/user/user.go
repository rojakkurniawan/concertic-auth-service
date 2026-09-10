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
	query, args, err := r.Builder.Insert("users").Columns("id", "email", "full_name", "password_hash", "role", "created_at", "updated_at").Values(user.ID, user.Email, user.FullName, user.PasswordHash, user.Role, user.CreatedAt, user.UpdatedAt).ToSql()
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

// Update persists identity and credential changes for an existing user.
func (r *Repo) Update(ctx context.Context, user *entity.User) error {
	query, args, err := r.Builder.Update("users").Set("email", user.Email).Set("full_name", user.FullName).Set("password_hash", user.PasswordHash).Set("role", user.Role).Set("updated_at", user.UpdatedAt).Where(sq.Eq{"id": user.ID}).ToSql()
	if err != nil {
		return fmt.Errorf("user.Repo.Update: r.Builder.Update.ToSql: %w", err)
	}

	tag, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return entity.ErrUserAlreadyExists
		}

		return fmt.Errorf("user.Repo.Update: r.Pool.Exec: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return entity.ErrUserNotFound
	}

	return nil
}

// UpdateRole assigns a role to a user and archives the organizer profile of a user who is no longer an organizer.
func (r *Repo) UpdateRole(ctx context.Context, user *entity.User) error {
	roleQuery, roleArgs, err := r.Builder.Update("users").Set("role", user.Role).Set("updated_at", user.UpdatedAt).Where(sq.Eq{"id": user.ID}).ToSql()
	if err != nil {
		return fmt.Errorf("user.Repo.UpdateRole: r.Builder.Update.ToSql: %w", err)
	}

	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("user.Repo.UpdateRole: r.Pool.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, roleQuery, roleArgs...)
	if err != nil {
		return fmt.Errorf("user.Repo.UpdateRole: tx.Exec: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return entity.ErrUserNotFound
	}

	if user.Role != entity.RoleOrganizer {
		archiveQuery, archiveArgs, err := r.Builder.Update("organizer_profiles").
			Set("deleted_at", user.UpdatedAt).
			Set("updated_at", user.UpdatedAt).
			Where(sq.Eq{"user_id": user.ID, "deleted_at": nil}).
			ToSql()
		if err != nil {
			return fmt.Errorf("user.Repo.UpdateRole: r.Builder.Update.ToSql: %w", err)
		}

		if _, err := tx.Exec(ctx, archiveQuery, archiveArgs...); err != nil {
			return fmt.Errorf("user.Repo.UpdateRole: tx.Exec: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("user.Repo.UpdateRole: tx.Commit: %w", err)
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
	query, args, err := r.Builder.Select("id", "email", "full_name", "password_hash", "role", "created_at", "updated_at").From("users").Where(sq.Eq{column: value}).ToSql()
	if err != nil {
		return entity.User{}, fmt.Errorf("user.Repo.getUser: r.Builder.Select.ToSql: %w", err)
	}

	var user entity.User

	err = r.Pool.QueryRow(ctx, query, args...).Scan(&user.ID, &user.Email, &user.FullName, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, entity.ErrUserNotFound
		}

		return entity.User{}, fmt.Errorf("user.Repo.getUser: r.Pool.QueryRow.Scan: %w", err)
	}

	return user, nil
}

// List returns a paginated set of users filtered by optional search text and role.
func (r *Repo) List(ctx context.Context, limit, offset uint64, search string, role entity.Role) ([]entity.User, int64, error) {
	filters := sq.And{}

	if search != "" {
		pattern := "%" + search + "%"
		filters = append(filters, sq.Or{
			sq.ILike{"email": pattern},
			sq.ILike{"full_name": pattern},
		})
	}

	if role != "" {
		filters = append(filters, sq.Eq{"role": role})
	}

	countBuilder := r.Builder.Select("COUNT(*)").From("users")
	listBuilder := r.Builder.Select("id", "email", "full_name", "role", "created_at", "updated_at").From("users")

	if len(filters) > 0 {
		countBuilder = countBuilder.Where(filters)
		listBuilder = listBuilder.Where(filters)
	}

	countQuery, countArgs, err := countBuilder.ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("user.Repo.List: countBuilder.ToSql: %w", err)
	}

	var total int64

	if err := r.Pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("user.Repo.List: r.Pool.QueryRow.Scan: %w", err)
	}

	listQuery, listArgs, err := listBuilder.OrderBy("created_at DESC").Limit(limit).Offset(offset).ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("user.Repo.List: listBuilder.ToSql: %w", err)
	}

	rows, err := r.Pool.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("user.Repo.List: r.Pool.Query: %w", err)
	}
	defer rows.Close()

	users := make([]entity.User, 0)

	for rows.Next() {
		var user entity.User

		if err := rows.Scan(&user.ID, &user.Email, &user.FullName, &user.Role, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("user.Repo.List: rows.Scan: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("user.Repo.List: rows.Err: %w", err)
	}

	return users, total, nil
}
