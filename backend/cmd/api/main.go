package main

import (
	"context"
	"os"

	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db"
	"github.com/luponetn/jumpr/internal/db/sqlc"
	"github.com/luponetn/jumpr/internal/logger"
)

func main() {
	logger.Init(os.Getenv("APP_ENV"))

	cfg, err := config.LoadEnv()
	if err != nil {
		logger.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	log := logger.Init(cfg.AppEnv)

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := sqlc.New(pool)
	_ = queries

	log.Info("connected to database")
	log.Info("starting jumpr api", "env", cfg.AppEnv, "port", cfg.Port)
}
