package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

// @Summary     Get organizer profile
// @Description Get the current organizer's brand profile
// @ID          organizer-profile
// @Tags        Organizer
// @Produce     json
// @Success     200 {object} response.OrganizerProfileResponse
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /auth/user/organizer [get]
func (r *V1) getOwnOrganizerProfile(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	profile, err := r.o.GetOwnProfile(ctx.Request.Context(), identity.UserID)
	if err != nil {
		if errors.Is(err, entity.ErrOrganizerProfileNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeOrganizerProfileNotFound, "organizer profile not found")
			return
		}

		r.l.Error(err, "v1.V1.getOwnOrganizerProfile: r.o.GetOwnProfile")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewOrganizerProfileResponse(profile))
}

// @Summary     Update organizer profile
// @Description Create or partially update the current organizer's brand profile
// @ID          update-organizer-profile
// @Tags        Organizer
// @Accept      json
// @Produce     json
// @Param       request body request.UpdateOrganizerProfile true "Organizer profile fields to update"
// @Success     200 {object} response.OrganizerProfileResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /auth/user/organizer [patch]
func (r *V1) updateOwnOrganizerProfile(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	var body request.UpdateOrganizerProfile

	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	profile, err := r.o.UpdateOwnProfile(ctx.Request.Context(), identity.UserID, entity.OrganizerProfileUpdate{
		OrganizerName: body.OrganizerName,
		Instagram:     body.Instagram,
		Twitter:       body.Twitter,
		TikTok:        body.TikTok,
		Website:       body.Website,
	})
	if err != nil {
		if errors.Is(err, entity.ErrInvalidRequest) {
			message := "invalid request"
			var invalid entity.InvalidRequestError
			if errors.As(err, &invalid) && invalid.Reason != "" {
				message = invalid.Reason
			}

			errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, message)
			return
		}

		if errors.Is(err, entity.ErrOrganizerProfileNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeOrganizerProfileNotFound, "organizer profile not found")
			return
		}

		r.l.Error(err, "v1.V1.updateOwnOrganizerProfile: r.o.UpdateOwnProfile")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewOrganizerProfileResponse(profile))
}

// @Summary     Get public organizer profile
// @Description Get a public organizer brand profile by user ID
// @ID          get-public-organizer-profile
// @Tags        Organizer
// @Produce     json
// @Param       userID path string true "Organizer user ID"
// @Success     200 {object} response.OrganizerProfileResponse
// @Failure     400 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Router      /auth/organizers/{userID} [get]
func (r *V1) getPublicOrganizerProfile(ctx *gin.Context) {
	userID := ctx.Param("userID")

	if err := uuid.Validate(userID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid user ID")
		return
	}

	profile, err := r.o.GetProfile(ctx.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) || errors.Is(err, entity.ErrOrganizerProfileNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeOrganizerProfileNotFound, "organizer profile not found")
			return
		}

		r.l.Error(err, "v1.V1.getPublicOrganizerProfile: r.o.GetProfile")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewOrganizerProfileResponse(profile))
}

// @Summary     Get organizer profile by user ID
// @Description Get an organizer profile for administration
// @ID          admin-get-organizer-profile
// @Tags        Admin
// @Produce     json
// @Param       userID path string true "User ID"
// @Success     200 {object} response.OrganizerProfileResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /auth/admin/users/{userID}/organizer [get]
func (r *V1) getOrganizerProfileByUserID(ctx *gin.Context) {
	userID := ctx.Param("userID")

	if err := uuid.Validate(userID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid user ID")
		return
	}

	profile, err := r.o.GetProfile(ctx.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeUserNotFound, "user not found")
			return
		}

		if errors.Is(err, entity.ErrOrganizerProfileNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeOrganizerProfileNotFound, "organizer profile not found")
			return
		}

		r.l.Error(err, "v1.V1.getOrganizerProfileByUserID: r.o.GetProfile")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewOrganizerProfileResponse(profile))
}

// @Summary     Update organizer profile by user ID
// @Description Create or partially update an organizer profile for administration
// @ID          admin-update-organizer-profile
// @Tags        Admin
// @Accept      json
// @Produce     json
// @Param       userID  path string                         true "User ID"
// @Param       request body request.UpdateOrganizerProfile true "Organizer profile fields to update"
// @Success     200 {object} response.OrganizerProfileResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /auth/admin/users/{userID}/organizer [patch]
func (r *V1) updateOrganizerProfileByUserID(ctx *gin.Context) {
	userID := ctx.Param("userID")

	if err := uuid.Validate(userID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid user ID")
		return
	}

	var body request.UpdateOrganizerProfile

	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	profile, err := r.o.UpdateProfile(ctx.Request.Context(), userID, entity.OrganizerProfileUpdate{
		OrganizerName: body.OrganizerName,
		Instagram:     body.Instagram,
		Twitter:       body.Twitter,
		TikTok:        body.TikTok,
		Website:       body.Website,
	})
	if err != nil {
		if errors.Is(err, entity.ErrInvalidRequest) {
			message := "invalid request"
			var invalid entity.InvalidRequestError
			if errors.As(err, &invalid) && invalid.Reason != "" {
				message = invalid.Reason
			}

			errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, message)
			return
		}

		if errors.Is(err, entity.ErrForbidden) {
			errorResponse(ctx, http.StatusForbidden, response.CodeForbidden, "user is not an organizer")
			return
		}

		if errors.Is(err, entity.ErrUserNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeUserNotFound, "user not found")
			return
		}

		if errors.Is(err, entity.ErrOrganizerProfileNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeOrganizerProfileNotFound, "organizer profile not found")
			return
		}

		r.l.Error(err, "v1.V1.updateOrganizerProfileByUserID: r.o.UpdateProfile")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewOrganizerProfileResponse(profile))
}
