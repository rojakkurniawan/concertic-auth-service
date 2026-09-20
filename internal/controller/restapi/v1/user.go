package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

// @Summary     Get profile
// @Description Get current user profile
// @ID          profile
// @Tags        User
// @Produce     json
// @Success     200 {object} response.UserResponse
// @Failure     401 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /user/profile [get]
func (r *V1) profile(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	user, err := r.u.GetUser(ctx.Request.Context(), identity.UserID)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeUserNotFound, "user not found")
			return
		}

		r.l.Error(err, "v1.V1.profile: r.u.GetUser")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewUserResponse(user))
}

// @Summary     Update profile
// @Description Update the current user's email and/or full name
// @ID          update-profile
// @Tags        User
// @Accept      json
// @Produce     json
// @Param       request body request.UpdateProfile true "Profile fields to update"
// @Success     200 {object} response.UserResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     409 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /user/profile [patch]
func (r *V1) updateProfile(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	var body request.UpdateProfile

	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	user, err := r.u.UpdateProfile(ctx.Request.Context(), identity.UserID, body.Email, body.FullName)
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

		if errors.Is(err, entity.ErrUserNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeUserNotFound, "user not found")
			return
		}

		if errors.Is(err, entity.ErrUserAlreadyExists) {
			errorResponse(ctx, http.StatusConflict, response.CodeUserAlreadyExists, "user already exists")
			return
		}

		r.l.Error(err, "v1.V1.updateProfile: r.u.UpdateProfile")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewUserResponse(user))
}

// @Summary     Change password
// @Description Change the current user's password
// @ID          change-password
// @Tags        User
// @Accept      json
// @Produce     json
// @Param       request body request.ChangePassword true "Current and new password"
// @Success     204
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /user/password [patch]
func (r *V1) changePassword(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	var body request.ChangePassword

	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	err := r.u.ChangePassword(ctx.Request.Context(), identity.UserID, body.CurrentPassword, body.NewPassword)
	if err != nil {
		if errors.Is(err, entity.ErrInvalidCredentials) {
			errorResponse(ctx, http.StatusUnauthorized, response.CodeInvalidCredentials, "invalid current password")
			return
		}

		if errors.Is(err, entity.ErrUserNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeUserNotFound, "user not found")
			return
		}

		r.l.Error(err, "v1.V1.changePassword: r.u.ChangePassword")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.Status(http.StatusNoContent)
}
