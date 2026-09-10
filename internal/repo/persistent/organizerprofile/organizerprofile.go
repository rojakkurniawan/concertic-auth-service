package organizerprofile

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/postgres"
)

const _profileColumns = "id, user_id, organizer_name, instagram, twitter, tiktok, website, created_at, updated_at"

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
		Columns("id", "user_id", "organizer_name", "instagram", "twitter", "tiktok", "website", "created_at", "updated_at").
		Values(profile.ID, profile.UserID, profile.OrganizerName, profile.Instagram, profile.Twitter, profile.TikTok, profile.Website, profile.CreatedAt, profile.UpdatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.Store: r.Builder.Insert.ToSql: %w", err)
	}

	_, err = r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.Store: r.Pool.Exec: %w", err)
	}

	return nil
}

// Update persists organizer profile field changes. Archived profiles are immutable.
func (r *Repo) Update(ctx context.Context, profile *entity.OrganizerProfile) error {
	query, args, err := r.Builder.Update("organizer_profiles").
		Set("organizer_name", profile.OrganizerName).
		Set("instagram", profile.Instagram).
		Set("twitter", profile.Twitter).
		Set("tiktok", profile.TikTok).
		Set("website", profile.Website).
		Set("updated_at", profile.UpdatedAt).
		Where(sq.Eq{"id": profile.ID, "deleted_at": nil}).
		ToSql()
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.Update: r.Builder.Update.ToSql: %w", err)
	}

	tag, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("organizerprofile.Repo.Update: r.Pool.Exec: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return entity.ErrOrganizerProfileNotFound
	}

	return nil
}

// GetByUserID returns the organizer profile of a user, excluding archived rows.
func (r *Repo) GetByUserID(ctx context.Context, userID string) (entity.OrganizerProfile, error) {
	query, args, err := r.Builder.Select(_profileColumns).
		From("organizer_profiles").
		Where(sq.Eq{"user_id": userID, "deleted_at": nil}).
		ToSql()
	if err != nil {
		return entity.OrganizerProfile{}, fmt.Errorf("organizerprofile.Repo.GetByUserID: r.Builder.Select.ToSql: %w", err)
	}

	profile, err := r.scanProfile(ctx, query, args)
	if err != nil {
		return entity.OrganizerProfile{}, fmt.Errorf("organizerprofile.Repo.GetByUserID: %w", err)
	}

	return profile, nil
}

func (r *Repo) scanProfile(ctx context.Context, query string, args []any) (entity.OrganizerProfile, error) {
	var profile entity.OrganizerProfile

	err := r.Pool.QueryRow(ctx, query, args...).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.OrganizerName,
		&profile.Instagram,
		&profile.Twitter,
		&profile.TikTok,
		&profile.Website,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.OrganizerProfile{}, entity.ErrOrganizerProfileNotFound
		}

		return entity.OrganizerProfile{}, fmt.Errorf("organizerprofile.Repo.scanProfile: r.Pool.QueryRow.Scan: %w", err)
	}

	return profile, nil
}
