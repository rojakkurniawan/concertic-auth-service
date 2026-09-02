package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rojakkurniawan/concertic-auth-service/config"
	"github.com/rojakkurniawan/concertic-auth-service/internal/controller/restapi"
	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	cacheSessionBlacklistRepo "github.com/rojakkurniawan/concertic-auth-service/internal/repo/cache/sessionblacklist"
	persistUserRepo "github.com/rojakkurniawan/concertic-auth-service/internal/repo/persistent/user"
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase/user"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/httpserver"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/jwt"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/logger"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/metrics"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/postgres"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/redis"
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

func initUseCases(pg *postgres.Postgres, jwtManager *jwt.Manager, sessionBlacklistRepo repo.SessionBlacklistRepo) useCases {
	userRepo := persistUserRepo.New(pg)

	return useCases{
		user: user.New(userRepo, sessionBlacklistRepo, jwtManager),
	}
}

func initServers(cfg *config.Config, pg *postgres.Postgres, redisClient *redis.Redis, uc useCases, jwtManager *jwt.Manager, sessionBlacklistRepo repo.SessionBlacklistRepo, m *metrics.Metrics, l logger.Interface) servers {
	httpServer := httpserver.New(l, httpserver.Port(cfg.HTTP.Port))

	healthCheckers := []restapi.HealthChecker{pg, redisClient}

	restapi.NewRouter(httpServer.App, uc.user, healthCheckers, jwtManager, sessionBlacklistRepo, m, cfg.Swagger.Enabled, l)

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

	jwtManager, err := jwt.New(cfg.JWT.Secret, cfg.JWT.AccessTokenExpiry, cfg.JWT.RefreshTokenExpiry)
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: jwt.New: %w", err))
	}

	pg, err := postgres.New(cfg.PG.URL, postgres.MaxPoolSize(cfg.PG.PoolMax), postgres.Timezone(cfg.PG.Timezone))
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: postgres.New: %w", err))
	}
	defer pg.Close()

	redisClient, err := redis.New(cfg.Redis.URL, redis.PoolSize(cfg.Redis.PoolMax))
	if err != nil {
		l.Fatal(fmt.Errorf("app.Run: redis.New: %w", err))
	}
	defer redisClient.Close()

	sessionBlacklistRepo := cacheSessionBlacklistRepo.New(redisClient)

	m := initMetrics(cfg)
	uc := initUseCases(pg, jwtManager, sessionBlacklistRepo)
	s := initServers(cfg, pg, redisClient, uc, jwtManager, sessionBlacklistRepo, m, l)

	s.startServers()

	l.Info("app.Run: %s version %s started", cfg.App.Name, cfg.App.Version)

	s.waitForShutdown(l)
}
