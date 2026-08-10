package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

// profile -.
func (r *V1) profile(ctx *gin.Context) {
	value, exists := ctx.Get(middleware.UserIDContextKey)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, "unauthorized")

		return
	}

	userID, ok := value.(string)
	if !ok || userID == "" {
		errorResponse(ctx, http.StatusUnauthorized, "unauthorized")

		return
	}

	user, err := r.u.GetUser(ctx.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			errorResponse(ctx, http.StatusNotFound, "user not found")

			return
		}

		r.l.Error(err, "restapi - v1 - profile")
		errorResponse(ctx, http.StatusInternalServerError, "internal server error")

		return
	}

	ctx.JSON(http.StatusOK, response.NewUser(user))
}
