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
	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

// Server holds the Gin router, database queries, configuration, and logger.
type Server struct {
	router  *gin.Engine
	queries *sqlc.Queries
	config  *config.Config
	logger  *slog.Logger
}

// New initializes a Server with Gin middleware, CORS, and routes configured.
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

// Router returns the underlying Gin engine.
func (s *Server) Router() *gin.Engine {
	return s.router
}

// SetupRoutes wires application routes and module endpoints onto the Gin router.
func (s *Server) SetupRoutes() {
	s.router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
	})

	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := s.router.Group("/api/v1")
	_ = api // Module route groups will be mounted here.
}

// Start runs the HTTP server and shuts it down gracefully when ctx is canceled.
func (s *Server) Start(ctx context.Context) error {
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
		return err
	case <-ctx.Done():
		s.logger.Info("shutting down http server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		s.logger.Info("http server stopped")
		return nil
	}
}
