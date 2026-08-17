package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

// @Summary     Register
// @Description Register a new user
// @ID          register
// @Tags        Auth
// @Produce     json
// @Param       request body     request.Register true "Registration data"
// @Success     201 {object} response.UserResponse
// @Failure     400     {object} response.Error
// @Failure     409     {object} response.Error
// @Failure     500     {object} response.Error
// @Router      /auth/register [post]
func (r *V1) register(ctx *gin.Context) {
	var body request.Register

	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	user, err := r.u.Register(ctx.Request.Context(), body.Username, body.Email, body.Password)
	if err != nil {
		if errors.Is(err, entity.ErrUserAlreadyExists) {
			errorResponse(ctx, http.StatusConflict, response.CodeUserAlreadyExists, "user already exists")
			return
		}

		r.l.Error(err, "v1.V1.register: r.u.Register")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusCreated, response.NewUserResponse(user))
}

// @Summary     Login
// @Description Authenticate user and get JWT token
// @ID          login
// @Tags        Auth
// @Produce     json
// @Param       request body     request.Login true "Login credentials"
// @Success     200     {object} response.TokenResponse
// @Failure     400     {object} response.Error
// @Failure     401     {object} response.Error
// @Failure     500     {object} response.Error
// @Router      /auth/login [post]
func (r *V1) login(ctx *gin.Context) {
	var body request.Login

	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	token, err := r.u.Login(ctx.Request.Context(), body.Email, body.Password)
	if err != nil {
		if errors.Is(err, entity.ErrInvalidCredentials) {
			errorResponse(ctx, http.StatusUnauthorized, response.CodeInvalidCredentials, "invalid credentials")
			return
		}

		r.l.Error(err, "v1.V1.login: r.u.Login")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTokenResponse(token))
}
