package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rojakkurniawan/concertic-auth-service/config"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi"
	persistRefreshTokenRepo "github.com/rojakkurniawan/concertic-auth-service/internal/repo/persistent/refreshtoken"
	persistUserRepo "github.com/rojakkurniawan/concertic-auth-service/internal/repo/persistent/user"
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase/user"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/httpserver"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/jwt"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/logger"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/metrics"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/postgres"
)

type useCases struct {
	user usecase.User
}

type servers struct {
	http *httpserver.Server
}

func initMetrics(cfg *config.Config) *metrics.Metrics {
	if !cfg.Metrics.Enabled {
		return nil
	}

	return metrics.New()
}

func initUseCases(cfg *config.Config, pg *postgres.Postgres, jwtManager *jwt.Manager) useCases {
	userRepo := persistUserRepo.New(pg)
	refreshTokenRepo := persistRefreshTokenRepo.New(pg)

	return useCases{
		user: user.New(
			userRepo,
			refreshTokenRepo,
			jwtManager,
			cfg.RefreshToken.Expiry,
		),
	}
}

func initServers(cfg *config.Config, pg *postgres.Postgres, uc useCases, jwtManager *jwt.Manager, m *metrics.Metrics, l logger.Interface) servers {
	httpServer := httpserver.New(l, httpserver.Port(cfg.HTTP.Port))

	restapi.NewRouter(httpServer.App, uc.user, pg, jwtManager, m, cfg.Swagger.Enabled, l)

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
		l.Info("app.servers.waitForShutdown: received signal: %s", sig.String())

	case err := <-s.http.Notify():
		l.Error(fmt.Errorf("app.servers.waitForShutdown: s.http.Notify: %w", err))
	}

	s.shutdownServers(l)
}

func (s *servers) shutdownServers(l logger.Interface) {
	if err := s.http.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app.servers.shutdownServers: s.http.Shutdown: %w", err))
	}
}

// Run initializes application dependencies and manages the server lifecycle.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	jwtManager, err := jwt.New(
		cfg.JWT.PrivateKeyPath,
		cfg.JWT.PublicKeyPath,
		cfg.JWT.KeyID,
		cfg.JWT.Issuer,
		cfg.JWT.Audience,
		cfg.JWT.TokenExpiry,
	)
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: jwt.New: %w", err))
	}

	pg, err := postgres.New(
		cfg.PG.URL,
		postgres.MaxPoolSize(cfg.PG.PoolMax),
		postgres.Timezone(cfg.PG.Timezone),
	)
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: postgres.New: %w", err))
	}
	defer pg.Close()

	m := initMetrics(cfg)
	uc := initUseCases(cfg, pg, jwtManager)
	s := initServers(cfg, pg, uc, jwtManager, m, l)

	s.startServers()

	l.Info("app.Run: %s version %s started", cfg.App.Name, cfg.App.Version)

	s.waitForShutdown(l)
}
