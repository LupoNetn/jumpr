package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db"
	"github.com/luponetn/jumpr/internal/db/sqlc"
	"github.com/luponetn/jumpr/internal/logger"
	"github.com/luponetn/jumpr/internal/server"
)

func main() {
	logger.Init(os.Getenv("APP_ENV"))

	cfg, err := config.LoadEnv()
	if err != nil {
		logger.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	log := logger.Init(cfg.AppEnv)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := sqlc.New(pool)
	log.Info("connected to database")

	srv := server.New(cfg, queries, log)
	if err := srv.Start(ctx); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
