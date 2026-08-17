package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/jwt"
)

const _bearerParts = 2

// UserIDContextKey identifies the authenticated user ID stored in the Gin context.
const UserIDContextKey = "userID"

// Auth creates middleware that validates a Bearer token and stores its user ID.
func Auth(jwtManager *jwt.Manager) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := strings.TrimSpace(ctx.GetHeader("Authorization"))
		if header == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized,
				response.NewError(response.CodeAuthorizationRequired, "authorization header is required"),
			)
			return
		}

		parts := strings.Fields(header)
		if len(parts) != _bearerParts || !strings.EqualFold(parts[0], "Bearer") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized,
				response.NewError(response.CodeInvalidAuthorizationHeader, "authorization header must use Bearer scheme"),
			)
			return
		}

		userID, err := jwtManager.ParseToken(parts[1])
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized,
				response.NewError(response.CodeInvalidToken, "invalid or expired token"),
			)
			return
		}

		ctx.Set(UserIDContextKey, userID)
		ctx.Next()
	}
}
