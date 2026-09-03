package entity

import "errors"

var (
	// ErrInvalidRequest indicates that the request does not contain a usable change.
	ErrInvalidRequest = errors.New("invalid request")

	// ErrUserNotFound indicates that the requested user does not exist.
	ErrUserNotFound = errors.New("user not found")

	// ErrUserAlreadyExists indicates that the email is already registered.
	ErrUserAlreadyExists = errors.New("user already exists")

	// ErrInvalidCredentials indicates that the supplied login credentials are invalid.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrInvalidAccessToken indicates that an access token is invalid or expired.
	ErrInvalidAccessToken = errors.New("invalid access token")

	// ErrInvalidRefreshToken indicates that a refresh token is invalid, expired, or revoked.
	ErrInvalidRefreshToken = errors.New("invalid refresh token")

	// ErrForbidden indicates that the caller is not allowed to perform the operation.
	ErrForbidden = errors.New("forbidden")

	// ErrOrganizerProfileNotFound indicates that the organizer profile does not exist.
	ErrOrganizerProfileNotFound = errors.New("organizer profile not found")
)

// InvalidRequestError is an ErrInvalidRequest with a client-safe reason.
type InvalidRequestError struct {
	Reason string
}

func (e InvalidRequestError) Error() string {
	if e.Reason == "" {
		return ErrInvalidRequest.Error()
	}

	return e.Reason
}

func (e InvalidRequestError) Unwrap() error {
	return ErrInvalidRequest
}

// InvalidRequest returns an ErrInvalidRequest annotated with a client-safe reason.
func InvalidRequest(reason string) error {
	return InvalidRequestError{Reason: reason}
}
