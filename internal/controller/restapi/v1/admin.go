package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
// @Router      /admin/users/{userID} [get]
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
