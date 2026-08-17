package v1

import (
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/logger"
)

// V1 provides handlers for version 1 of the REST API.
type V1 struct {
	u usecase.User
	l logger.Interface
}
