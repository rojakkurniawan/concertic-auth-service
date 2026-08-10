// Package app configures and runs application.
package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rojakkurniawan/concertic-auth-service/config"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi"
	persistUserRepo "github.com/rojakkurniawan/concertic-auth-service/internal/repo/persistent/user"
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase/user"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/httpserver"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/jwt"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/logger"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/postgres"
)

type useCases struct {
	user usecase.User
}

type servers struct {
	http *httpserver.Server
}

func initUseCases(pg *postgres.Postgres, jwtManager *jwt.Manager) useCases {
	userRepo := persistUserRepo.New(pg)

	return useCases{
		user: user.New(userRepo, jwtManager),
	}
}

func initServers(cfg *config.Config, uc useCases, jwtManager *jwt.Manager, l logger.Interface) servers {
	httpServer := httpserver.New(l,
		httpserver.Port(cfg.HTTP.Port),
		httpserver.ReadTimeout(cfg.HTTP.ReadTimeout),
		httpserver.WriteTimeout(cfg.HTTP.WriteTimeout),
		httpserver.ShutdownTimeout(cfg.HTTP.ShutdownTimeout),
	)

	restapi.NewRouter(httpServer.App, uc.user, jwtManager, l)

	return servers{
		http: httpServer,
	}
}

func (s *servers) startServers() {
	s.http.Start()
}

func (s *servers) waitForShutdown(l logger.Interface) {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupt)

	select {
	case sig := <-interrupt:
		l.Info("app - Run - signal: %s", sig.String())

	case err := <-s.http.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	s.shutdownServers(l)
}

func (s *servers) shutdownServers(l logger.Interface) {
	if err := s.http.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}
}

// Run creates objects via constructors.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	// Repository
	pg, err := postgres.New(cfg.PG.URL, postgres.MaxPoolSize(cfg.PG.PoolMax), postgres.ConnAttempts(cfg.PG.ConnAttempts), postgres.ConnTimeout(cfg.PG.ConnTimeout), postgres.Timezone(cfg.PG.Timezone))
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - postgres.New: %w", err))
	}
	defer pg.Close()

	// JWT
	jwtManager := jwt.New(cfg.JWT.Secret, cfg.JWT.TokenExpiry)

	uc := initUseCases(pg, jwtManager)
	s := initServers(cfg, uc, jwtManager, l)

	s.startServers()

	l.Info("%s version %s started", cfg.App.Name, cfg.App.Version)

	s.waitForShutdown(l)
}
