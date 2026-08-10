package v1

import (
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/logger"
)

// V1 -.
type V1 struct {
	u usecase.User
	l logger.Interface
}
