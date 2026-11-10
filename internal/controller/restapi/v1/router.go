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
func NewRoutes(apiV1Group *gin.RouterGroup, u usecase.User, o usecase.Organizer, jwtManager *jwt.Manager, sessionRepo repo.SessionRepo, l logger.Interface) {
	r := &V1{
		u: u,
		o: o,
		l: l,
	}

	authGroup := apiV1Group.Group("/auth")
	{
		authGroup.POST("/register", r.register)
		authGroup.POST("/login", r.login)
		authGroup.POST("/refresh", r.refresh)
		authGroup.GET("/organizers/:userID", r.getPublicOrganizerProfile)
	}

	protected := apiV1Group.Group("", middleware.Auth(jwtManager, sessionRepo))
	protectedAuth := protected.Group("/auth")
	{
		protectedAuth.POST("/logout", r.logout)
		protectedAuth.GET("/user", r.profile)
		protectedAuth.PATCH("/user", r.updateProfile)
		protectedAuth.PATCH("/user/password", r.changePassword)

		account := protectedAuth.Group("/user", middleware.RequireRoles(entity.RoleOrganizer))
		{
			account.GET("/organizer", r.getOwnOrganizerProfile)
			account.PATCH("/organizer", r.updateOwnOrganizerProfile)
		}

		admin := protectedAuth.Group("/admin", middleware.RequireRoles(entity.RoleAdmin))
		{
			admin.GET("/users", r.listUsers)
			admin.GET("/users/:userID", r.getUserByID)
			admin.PATCH("/users/:userID/role", r.updateUserRole)
			admin.GET("/users/:userID/organizer", r.getOrganizerProfileByUserID)
			admin.PATCH("/users/:userID/organizer", r.updateOrganizerProfileByUserID)
		}
	}
}
