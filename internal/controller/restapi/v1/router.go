package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/jwt"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/logger"
)

// NewRoutes registers public and protected version 1 API routes.
func NewRoutes(apiV1Group *gin.RouterGroup, u usecase.User, jwtManager *jwt.Manager, sessionBlacklistRepo repo.SessionBlacklistRepo, l logger.Interface) {
	r := &V1{
		u: u,
		l: l,
	}

	// Register public authentication routes.
	authGroup := apiV1Group.Group("/auth")
	{
		authGroup.POST("/register", r.register)
		authGroup.POST("/login", r.login)
		authGroup.POST("/refresh", r.refresh)
	}

	// Register routes that require authentication.
	protected := apiV1Group.Group("", middleware.Auth(jwtManager, sessionBlacklistRepo))

	protectedAuthGroup := protected.Group("/auth")
	{
		protectedAuthGroup.POST("/logout", r.logout)
	}

	userGroup := protected.Group("/user")
	{
		userGroup.GET("/profile", r.profile)
		userGroup.PATCH("/profile", r.updateProfile)
		userGroup.PATCH("/password", r.changePassword)
	}

	adminGroup := protected.Group("/admin", middleware.RequireRoles(entity.RoleAdmin))
	{
		adminGroup.GET("/users", r.listUsers)
		adminGroup.GET("/users/:userID", r.getUserByID)
		adminGroup.PATCH("/users/:userID/role", r.updateUserRole)
	}
}
