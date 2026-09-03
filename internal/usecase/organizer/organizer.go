package organizer

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase"
)

var _handlePattern = regexp.MustCompile(`^[A-Za-z0-9._]+$`)

const (
	_maxOrganizerName = 100
	_minOrganizerName = 2
	_maxHandle        = 100
	_maxWebsite       = 255
)

// UseCase implements organizer profile operations.
type UseCase struct {
	users    repo.UserRepo
	profiles repo.OrganizerProfileRepo
}

// New creates an organizer use case.
func New(users repo.UserRepo, profiles repo.OrganizerProfileRepo) usecase.Organizer {
	return &UseCase{
		users:    users,
		profiles: profiles,
	}
}

// GetOwnProfile returns the caller's active organizer profile.
func (uc *UseCase) GetOwnProfile(ctx context.Context, userID string) (entity.OrganizerProfile, error) {
	profile, err := uc.profiles.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, entity.ErrOrganizerProfileNotFound) {
			return entity.OrganizerProfile{}, entity.ErrOrganizerProfileNotFound
		}

		return entity.OrganizerProfile{}, fmt.Errorf("organizer.UseCase.GetOwnProfile: uc.profiles.GetByUserID: %w", err)
	}

	if profile.DeletedAt != nil {
		return entity.OrganizerProfile{}, entity.ErrOrganizerProfileNotFound
	}

	return profile, nil
}

// UpdateOwnProfile creates or updates the caller's organizer profile.
func (uc *UseCase) UpdateOwnProfile(ctx context.Context, userID string, update entity.OrganizerProfileUpdate) (entity.OrganizerProfile, error) {
	profile, err := uc.updateProfile(ctx, userID, update)
	if err != nil {
		return entity.OrganizerProfile{}, fmt.Errorf("organizer.UseCase.UpdateOwnProfile: %w", err)
	}

	return profile, nil
}

// GetProfile returns an organizer profile for administration, including soft-deleted rows.
func (uc *UseCase) GetProfile(ctx context.Context, userID string) (entity.OrganizerProfile, error) {
	if _, err := uc.users.GetByID(ctx, userID); err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			return entity.OrganizerProfile{}, entity.ErrUserNotFound
		}

		return entity.OrganizerProfile{}, fmt.Errorf("organizer.UseCase.GetProfile: uc.users.GetByID: %w", err)
	}

	profile, err := uc.profiles.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, entity.ErrOrganizerProfileNotFound) {
			return entity.OrganizerProfile{}, entity.ErrOrganizerProfileNotFound
		}

		return entity.OrganizerProfile{}, fmt.Errorf("organizer.UseCase.GetProfile: uc.profiles.GetByUserID: %w", err)
	}

	return profile, nil
}

// UpdateProfile creates or updates an organizer profile for an organizer user.
func (uc *UseCase) UpdateProfile(ctx context.Context, userID string, update entity.OrganizerProfileUpdate) (entity.OrganizerProfile, error) {
	user, err := uc.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			return entity.OrganizerProfile{}, entity.ErrUserNotFound
		}

		return entity.OrganizerProfile{}, fmt.Errorf("organizer.UseCase.UpdateProfile: uc.users.GetByID: %w", err)
	}

	if user.Role != entity.RoleOrganizer {
		return entity.OrganizerProfile{}, entity.ErrForbidden
	}

	profile, err := uc.updateProfile(ctx, userID, update)
	if err != nil {
		return entity.OrganizerProfile{}, fmt.Errorf("organizer.UseCase.UpdateProfile: %w", err)
	}

	return profile, nil
}

func (uc *UseCase) updateProfile(ctx context.Context, userID string, update entity.OrganizerProfileUpdate) (entity.OrganizerProfile, error) {
	if update.OrganizerName == nil && update.Instagram == nil && update.Twitter == nil && update.TikTok == nil && update.Website == nil {
		return entity.OrganizerProfile{}, entity.InvalidRequest("at least one field must be provided")
	}

	if update.OrganizerName != nil {
		name := strings.TrimSpace(*update.OrganizerName)
		if len(name) < _minOrganizerName || len(name) > _maxOrganizerName {
			return entity.OrganizerProfile{}, entity.InvalidRequest("organizer_name must contain between 2 and 100 characters")
		}

		update.OrganizerName = &name
	}

	if update.Instagram != nil {
		handle, err := socialUsername("instagram", *update.Instagram)
		if err != nil {
			return entity.OrganizerProfile{}, err
		}

		update.Instagram = &handle
	}

	if update.Twitter != nil {
		handle, err := socialUsername("twitter", *update.Twitter)
		if err != nil {
			return entity.OrganizerProfile{}, err
		}

		update.Twitter = &handle
	}

	if update.TikTok != nil {
		handle, err := socialUsername("tiktok", *update.TikTok)
		if err != nil {
			return entity.OrganizerProfile{}, err
		}

		update.TikTok = &handle
	}

	if update.Website != nil {
		website := strings.TrimSpace(*update.Website)
		if website != "" {
			if len(website) > _maxWebsite {
				return entity.OrganizerProfile{}, entity.InvalidRequest("website must contain at most 255 characters")
			}

			parsed, err := url.ParseRequestURI(website)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
				return entity.OrganizerProfile{}, entity.InvalidRequest("website must be a valid http or https URL")
			}
		}

		update.Website = &website
	}

	profile, err := uc.profiles.GetByUserID(ctx, userID)
	if err != nil && !errors.Is(err, entity.ErrOrganizerProfileNotFound) {
		return entity.OrganizerProfile{}, fmt.Errorf("uc.profiles.GetByUserID: %w", err)
	}

	now := time.Now().UTC()

	if errors.Is(err, entity.ErrOrganizerProfileNotFound) {
		if update.OrganizerName == nil || *update.OrganizerName == "" {
			return entity.OrganizerProfile{}, entity.InvalidRequest("organizer_name is required for a new profile")
		}

		profile = entity.OrganizerProfile{
			ID:            uuid.New().String(),
			UserID:        userID,
			OrganizerName: *update.OrganizerName,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		applyUpdate(&profile, update)

		if err := uc.profiles.Store(ctx, &profile); err != nil {
			return entity.OrganizerProfile{}, fmt.Errorf("uc.profiles.Store: %w", err)
		}

		return profile, nil
	}

	profile.DeletedAt = nil
	profile.UpdatedAt = now
	applyUpdate(&profile, update)

	if err := uc.profiles.Update(ctx, &profile); err != nil {
		return entity.OrganizerProfile{}, fmt.Errorf("uc.profiles.Update: %w", err)
	}

	return profile, nil
}

func applyUpdate(profile *entity.OrganizerProfile, update entity.OrganizerProfileUpdate) {
	if update.OrganizerName != nil {
		profile.OrganizerName = *update.OrganizerName
	}

	if update.Instagram != nil {
		if *update.Instagram == "" {
			profile.Instagram = nil
		} else {
			profile.Instagram = update.Instagram
		}
	}

	if update.Twitter != nil {
		if *update.Twitter == "" {
			profile.Twitter = nil
		} else {
			profile.Twitter = update.Twitter
		}
	}

	if update.TikTok != nil {
		if *update.TikTok == "" {
			profile.TikTok = nil
		} else {
			profile.TikTok = update.TikTok
		}
	}

	if update.Website != nil {
		if *update.Website == "" {
			profile.Website = nil
		} else {
			profile.Website = update.Website
		}
	}
}

func socialUsername(field, raw string) (string, error) {
	handle := strings.TrimPrefix(strings.TrimSpace(raw), "@")
	if handle == "" {
		return "", nil
	}

	if len(handle) > _maxHandle || !_handlePattern.MatchString(handle) {
		return "", entity.InvalidRequest(field + " must be a username, not a URL")
	}

	return handle, nil
}
