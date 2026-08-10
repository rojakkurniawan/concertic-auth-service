package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

// register -.
func (r *V1) register(ctx *gin.Context) {
	var body request.Register

	if err := ctx.ShouldBindJSON(&body); err != nil {
		errorResponse(ctx, http.StatusBadRequest, "invalid request body")

		return
	}

	user, err := r.u.Register(ctx.Request.Context(), body.Username, body.Email, body.Password)
	if err != nil {
		if errors.Is(err, entity.ErrUserAlreadyExists) {
			errorResponse(ctx, http.StatusConflict, "user already exists")

			return
		}

		r.l.Error(err, "restapi - v1 - register")
		errorResponse(ctx, http.StatusInternalServerError, "internal server error")

		return
	}

	ctx.JSON(http.StatusCreated, response.NewUser(user))
}

// login -.
func (r *V1) login(ctx *gin.Context) {
	var body request.Login

	if err := ctx.ShouldBindJSON(&body); err != nil {
		errorResponse(ctx, http.StatusBadRequest, "invalid request body")

		return
	}

	token, err := r.u.Login(ctx.Request.Context(), body.Email, body.Password)
	if err != nil {
		if errors.Is(err, entity.ErrInvalidCredentials) {
			errorResponse(ctx, http.StatusUnauthorized, "invalid credentials")

			return
		}

		r.l.Error(err, "restapi - v1 - login")
		errorResponse(ctx, http.StatusInternalServerError, "internal server error")

		return
	}

	ctx.JSON(http.StatusOK, response.Token{Token: token})
}
