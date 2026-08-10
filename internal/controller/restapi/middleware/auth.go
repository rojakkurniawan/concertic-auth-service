package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rojakkurniawan/concertic-auth-service/pkg/jwt"
)

const _bearerParts = 2

// UserIDContextKey -.
const UserIDContextKey = "userID"

type errorResponse struct {
	Error string `json:"error"`
}

// Auth returns a JWT authentication middleware for Gin.
func Auth(jwtManager *jwt.Manager) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := strings.TrimSpace(ctx.GetHeader("Authorization"))
		if header == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{Error: "missing authorization header"})

			return
		}

		parts := strings.Fields(header)
		if len(parts) != _bearerParts || !strings.EqualFold(parts[0], "Bearer") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{Error: "invalid authorization header format"})

			return
		}

		userID, err := jwtManager.ParseToken(parts[1])
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse{Error: "invalid or expired token"})

			return
		}

		ctx.Set(UserIDContextKey, userID)
		ctx.Next()
	}
}
