package organizerprofile

import (
	"context"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/postgres"
)

const _profileColumns = "id, user_id, organizer_name, instagram, twitter, tiktok, website, created_at, updated_at, deleted_at"

// Repo implements organizer profile persistence using PostgreSQL.
type Repo struct {
	*postgres.Postgres
}

// New creates an organizer profile repository backed by a PostgreSQL connection pool.
func New(pg *postgres.Postgres) repo.OrganizerProfileRepo {
	return &Repo{pg}
}

// Store persists a new organizer profile.
func (r *Repo) Store(ctx context.Context, profile *entity.OrganizerProfile) error {
	query, args, err := r.Builder.Insert("organizer_profiles").
		Columns("id", "user_id", "organizer_name", "instagram", "twitter", "tiktok", "website", "created_at", "updated_at", "deleted_at").
		Values(profile.ID, profile.UserID, profile.OrganizerName, profile.Instagram, profile.Twitter, profile.TikTok, profile.Website, profile.CreatedAt, profile.UpdatedAt, profile.DeletedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.Store: r.Builder.Insert.ToSql: %w", err)
	}

	_, err = r.Querier(ctx).Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.Store: r.Querier.Exec: %w", err)
	}

	return nil
}

// Update persists organizer profile field changes.
func (r *Repo) Update(ctx context.Context, profile *entity.OrganizerProfile) error {
	query, args, err := r.Builder.Update("organizer_profiles").
		Set("organizer_name", profile.OrganizerName).
		Set("instagram", profile.Instagram).
		Set("twitter", profile.Twitter).
		Set("tiktok", profile.TikTok).
		Set("website", profile.Website).
		Set("updated_at", profile.UpdatedAt).
		Set("deleted_at", profile.DeletedAt).
		Where(sq.Eq{"id": profile.ID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.Update: r.Builder.Update.ToSql: %w", err)
	}

	tag, err := r.Querier(ctx).Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.Update: r.Querier.Exec: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return entity.ErrOrganizerProfileNotFound
	}

	return nil
}

// GetByUserID returns an organizer profile, including a soft-deleted row.
func (r *Repo) GetByUserID(ctx context.Context, userID string) (entity.OrganizerProfile, error) {
	query, args, err := r.Builder.Select(_profileColumns).From("organizer_profiles").Where(sq.Eq{"user_id": userID}).ToSql()
	if err != nil {
		return entity.OrganizerProfile{}, fmt.Errorf("organizerprofile.Repo.GetByUserID: r.Builder.Select.ToSql: %w", err)
	}

	profile, err := r.scanProfile(ctx, query, args)
	if err != nil {
		return entity.OrganizerProfile{}, fmt.Errorf("organizerprofile.Repo.GetByUserID: %w", err)
	}

	return profile, nil
}

// SoftDeleteByUserID marks an active organizer profile as deleted.
func (r *Repo) SoftDeleteByUserID(ctx context.Context, userID string) error {
	now := time.Now().UTC()

	query, args, err := r.Builder.Update("organizer_profiles").
		Set("deleted_at", now).
		Set("updated_at", now).
		Where(sq.Eq{"user_id": userID, "deleted_at": nil}).
		ToSql()
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.SoftDeleteByUserID: r.Builder.Update.ToSql: %w", err)
	}

	_, err = r.Querier(ctx).Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.SoftDeleteByUserID: r.Querier.Exec: %w", err)
	}

	return nil
}

// RestoreByUserID clears the soft-delete marker for an organizer profile.
func (r *Repo) RestoreByUserID(ctx context.Context, userID string) error {
	now := time.Now().UTC()

	query, args, err := r.Builder.Update("organizer_profiles").
		Set("deleted_at", nil).
		Set("updated_at", now).
		Where(sq.NotEq{"deleted_at": nil}).
		Where(sq.Eq{"user_id": userID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.RestoreByUserID: r.Builder.Update.ToSql: %w", err)
	}

	_, err = r.Querier(ctx).Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.RestoreByUserID: r.Querier.Exec: %w", err)
	}

	return nil
}

func (r *Repo) scanProfile(ctx context.Context, query string, args []any) (entity.OrganizerProfile, error) {
	var profile entity.OrganizerProfile

	err := r.Querier(ctx).QueryRow(ctx, query, args...).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.OrganizerName,
		&profile.Instagram,
		&profile.Twitter,
		&profile.TikTok,
		&profile.Website,
		&profile.CreatedAt,
		&profile.UpdatedAt,
		&profile.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.OrganizerProfile{}, entity.ErrOrganizerProfileNotFound
		}

		return entity.OrganizerProfile{}, fmt.Errorf("organizerprofile.Repo.scanProfile: r.Querier.QueryRow.Scan: %w", err)
	}

	return profile, nil
}
