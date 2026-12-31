package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/luponetn/jumpr/internal/apps"
	"github.com/luponetn/jumpr/internal/auth"
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
	"github.com/luponetn/jumpr/internal/deploy"
	"github.com/luponetn/jumpr/internal/githubapp"
)

type Server struct {
	router    *gin.Engine
	queries   *sqlc.Queries
	config    *config.Config
	logger    *slog.Logger
	deploySvc deploy.Service
}

func New(cfg *config.Config, queries *sqlc.Queries, log *slog.Logger) *Server {
	if strings.EqualFold(strings.TrimSpace(cfg.AppEnv), "production") {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(requestLogger(log))
	router.Use(corsMiddleware(cfg.CORSOrigins))

	s := &Server{
		router:  router,
		queries: queries,
		config:  cfg,
		logger:  log,
	}

	s.SetupRoutes()
	return s
}

func (s *Server) Router() *gin.Engine {
	return s.router
}

func (s *Server) SetupRoutes() {
	s.router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
	})

	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := s.router.Group("/api/v1")

	authSvc := auth.New(s.queries, s.config)
	authHandler := auth.NewHandler(authSvc, s.config)
	auth.NewRouter(api, authHandler).SetupRoutes()

	ghAppSvc := githubapp.New(s.queries, s.config)
	ghAppHandler := githubapp.NewHandler(ghAppSvc, s.config)
	githubapp.NewRouter(api, ghAppHandler, authSvc).SetupRoutes()

	appsSvc := apps.New(s.queries, ghAppSvc)
	apps.NewRouter(api, apps.NewHandler(appsSvc), authSvc).SetupRoutes()

	// The deploy service owns the in-process worker queue; the GitHub App
	// service mints the installation tokens it clones with.
	s.deploySvc = deploy.New(s.queries, s.config, ghAppSvc, s.logger)
	deploy.NewRouter(api, deploy.NewHandler(s.deploySvc, s.config), authSvc).SetupRoutes()
}

func (s *Server) Start(ctx context.Context) error {
	// Start the deployment worker first: it recovers interrupted work and
	// requeues queued deployments before new ones can be created.
	s.deploySvc.Start(ctx)

	addr := ":" + s.config.Port
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           s.router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		s.logger.Info("http server listening", "addr", addr, "env", s.config.AppEnv)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		s.deploySvc.Shutdown(shutdownCtx)
		return err
	case <-ctx.Done():
		s.logger.Info("shutting down http server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		s.logger.Info("http server stopped")

		// Stop the workers and every live app process they started.
		workerCtx, workerCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer workerCancel()
		s.deploySvc.Shutdown(workerCtx)
		return nil
	}
}
