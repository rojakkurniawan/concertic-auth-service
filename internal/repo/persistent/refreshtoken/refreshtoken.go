package refreshtoken

import (
	"context"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/postgres"
)

type databaseExecutor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

// Repo implements refresh token persistence using PostgreSQL.
type Repo struct {
	*postgres.Postgres
}

// New creates a refresh token repository backed by PostgreSQL.
func New(pg *postgres.Postgres) repo.RefreshTokenRepo {
	return &Repo{pg}
}

// Store persists a refresh token session.
func (r *Repo) Store(ctx context.Context, refreshToken *entity.RefreshToken) error {
	if err := r.store(ctx, r.Pool, refreshToken); err != nil {
		return fmt.Errorf("refreshtoken.Repo.Store: r.store: %w", err)
	}

	return nil
}

// Rotate replaces an active refresh token within the same session family.
func (r *Repo) Rotate(ctx context.Context, tokenHash string, replacementID string, replacementHash string, rotatedAt time.Time) (entity.RefreshToken, error) {
	tx, err := r.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return entity.RefreshToken{}, fmt.Errorf(
			"refreshtoken.Repo.Rotate: r.Pool.BeginTx: %w",
			err,
		)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	current, err := r.getForUpdate(ctx, tx, tokenHash)
	if err != nil {
		return entity.RefreshToken{}, fmt.Errorf(
			"refreshtoken.Repo.Rotate: r.getForUpdate: %w",
			err,
		)
	}

	if current.UsedAt != nil {
		if err := r.revokeFamily(ctx, tx, current.FamilyID, rotatedAt); err != nil {
			return entity.RefreshToken{}, fmt.Errorf(
				"refreshtoken.Repo.Rotate: r.revokeFamily: %w",
				err,
			)
		}

		if err := tx.Commit(ctx); err != nil {
			return entity.RefreshToken{}, fmt.Errorf(
				"refreshtoken.Repo.Rotate: tx.Commit: %w",
				err,
			)
		}

		return entity.RefreshToken{}, entity.ErrRefreshTokenReused
	}

	if current.RevokedAt != nil || !rotatedAt.Before(current.ExpiresAt) {
		return entity.RefreshToken{}, entity.ErrInvalidRefreshToken
	}

	query, args, err := r.Builder.
		Update("refresh_tokens").
		Set("used_at", rotatedAt).
		Where(sq.Eq{"id": current.ID}).
		Where("used_at IS NULL").
		ToSql()
	if err != nil {
		return entity.RefreshToken{}, fmt.Errorf(
			"refreshtoken.Repo.Rotate: r.Builder.Update.ToSql: %w",
			err,
		)
	}

	commandTag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return entity.RefreshToken{}, fmt.Errorf(
			"refreshtoken.Repo.Rotate: tx.Exec: %w",
			err,
		)
	}

	if commandTag.RowsAffected() != 1 {
		return entity.RefreshToken{}, fmt.Errorf(
			"refreshtoken.Repo.Rotate: unexpected affected rows: %d",
			commandTag.RowsAffected(),
		)
	}

	replacement := entity.RefreshToken{
		ID:        replacementID,
		FamilyID:  current.FamilyID,
		UserID:    current.UserID,
		TokenHash: replacementHash,
		ExpiresAt: current.ExpiresAt,
		CreatedAt: rotatedAt,
	}

	if err := r.store(ctx, tx, &replacement); err != nil {
		return entity.RefreshToken{}, fmt.Errorf(
			"refreshtoken.Repo.Rotate: r.store: %w",
			err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return entity.RefreshToken{}, fmt.Errorf(
			"refreshtoken.Repo.Rotate: tx.Commit: %w",
			err,
		)
	}

	return current, nil
}

// RevokeFamily revokes every refresh token in the matching session family.
func (r *Repo) RevokeFamily(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	tx, err := r.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("refreshtoken.Repo.RevokeFamily: r.Pool.BeginTx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	current, err := r.getForUpdate(ctx, tx, tokenHash)
	if err != nil {
		return fmt.Errorf("refreshtoken.Repo.RevokeFamily: r.getForUpdate: %w", err)
	}

	if err := r.revokeFamily(ctx, tx, current.FamilyID, revokedAt); err != nil {
		return fmt.Errorf("refreshtoken.Repo.RevokeFamily: r.revokeFamily: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("refreshtoken.Repo.RevokeFamily: tx.Commit: %w", err)
	}

	return nil
}

func (r *Repo) store(ctx context.Context, executor databaseExecutor, refreshToken *entity.RefreshToken) error {
	query, args, err := r.Builder.
		Insert("refresh_tokens").
		Columns(
			"id",
			"family_id",
			"user_id",
			"token_hash",
			"expires_at",
			"used_at",
			"revoked_at",
			"created_at",
		).
		Values(
			refreshToken.ID,
			refreshToken.FamilyID,
			refreshToken.UserID,
			refreshToken.TokenHash,
			refreshToken.ExpiresAt,
			refreshToken.UsedAt,
			refreshToken.RevokedAt,
			refreshToken.CreatedAt,
		).
		ToSql()
	if err != nil {
		return fmt.Errorf("refreshtoken.Repo.store: r.Builder.Insert.ToSql: %w", err)
	}

	if _, err := executor.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("refreshtoken.Repo.store: executor.Exec: %w", err)
	}

	return nil
}

func (r *Repo) getForUpdate(ctx context.Context, tx pgx.Tx, tokenHash string) (entity.RefreshToken, error) {
	query, args, err := r.Builder.
		Select(
			"id",
			"family_id",
			"user_id",
			"token_hash",
			"expires_at",
			"used_at",
			"revoked_at",
			"created_at",
		).
		From("refresh_tokens").
		Where(sq.Eq{"token_hash": tokenHash}).
		Suffix("FOR UPDATE").
		ToSql()
	if err != nil {
		return entity.RefreshToken{}, fmt.Errorf(
			"refreshtoken.Repo.getForUpdate: r.Builder.Select.ToSql: %w",
			err,
		)
	}

	var refreshToken entity.RefreshToken

	err = tx.QueryRow(ctx, query, args...).Scan(
		&refreshToken.ID,
		&refreshToken.FamilyID,
		&refreshToken.UserID,
		&refreshToken.TokenHash,
		&refreshToken.ExpiresAt,
		&refreshToken.UsedAt,
		&refreshToken.RevokedAt,
		&refreshToken.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.RefreshToken{}, entity.ErrInvalidRefreshToken
		}

		return entity.RefreshToken{}, fmt.Errorf(
			"refreshtoken.Repo.getForUpdate: tx.QueryRow.Scan: %w",
			err,
		)
	}

	return refreshToken, nil
}

func (r *Repo) revokeFamily(ctx context.Context, tx pgx.Tx, familyID string, revokedAt time.Time) error {
	query, args, err := r.Builder.
		Update("refresh_tokens").
		Set("revoked_at", revokedAt).
		Where(sq.Eq{"family_id": familyID}).
		Where("revoked_at IS NULL").
		ToSql()
	if err != nil {
		return fmt.Errorf(
			"refreshtoken.Repo.revokeFamily: r.Builder.Update.ToSql: %w",
			err,
		)
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("refreshtoken.Repo.revokeFamily: tx.Exec: %w", err)
	}

	return nil
}
