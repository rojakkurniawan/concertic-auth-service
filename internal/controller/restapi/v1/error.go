package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/response"
)

func errorResponse(ctx *gin.Context, code int, msg string) {
	ctx.AbortWithStatusJSON(code, response.Error{Error: msg})
}
