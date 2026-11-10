package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

// @Summary     Get user by ID
// @Description Get a user by ID for administration
// @ID          admin-get-user
// @Tags        Admin
// @Produce     json
// @Param       userID path string true "User ID"
// @Success     200 {object} response.UserResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /auth/admin/users/{userID} [get]
func (r *V1) getUserByID(ctx *gin.Context) {
	userID := ctx.Param("userID")

	if err := uuid.Validate(userID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid user ID")
		return
	}

	user, err := r.u.GetUser(ctx.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeUserNotFound, "user not found")
			return
		}

		r.l.Error(err, "v1.V1.getUserByID: r.u.GetUser")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewUserResponse(user))
}

// @Summary     List users
// @Description List users for administration
// @ID          admin-list-users
// @Tags        Admin
// @Produce     json
// @Param       page   query int    false "Page number"
// @Param       limit  query int    false "Page size"
// @Param       search query string false "Search email or full name"
// @Param       role   query string false "Filter by role"
// @Success     200 {object} response.UserListResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /auth/admin/users [get]
func (r *V1) listUsers(ctx *gin.Context) {
	var query request.ListUsers

	if err := ctx.ShouldBindQuery(&query); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid query parameters")
		return
	}

	list, err := r.u.ListUsers(ctx.Request.Context(), query.Page, query.Limit, query.Search, query.Role)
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

		r.l.Error(err, "v1.V1.listUsers: r.u.ListUsers")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewUserListResponse(list))
}

// @Summary     Update user role
// @Description Assign a role to a user
// @ID          admin-update-user-role
// @Tags        Admin
// @Accept      json
// @Produce     json
// @Param       userID  path string            true "User ID"
// @Param       request body request.UpdateRole true "Role assignment"
// @Success     200 {object} response.UserResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /auth/admin/users/{userID}/role [patch]
func (r *V1) updateUserRole(ctx *gin.Context) {
	userID := ctx.Param("userID")

	if err := uuid.Validate(userID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid user ID")
		return
	}

	var body request.UpdateRole

	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	user, err := r.u.UpdateRole(ctx.Request.Context(), userID, body.Role)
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

		r.l.Error(err, "v1.V1.updateUserRole: r.u.UpdateRole")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewUserResponse(user))
}
