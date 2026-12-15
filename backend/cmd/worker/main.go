package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"adtrafficmonitor/internal/app"
	"adtrafficmonitor/internal/config"
	"adtrafficmonitor/internal/dbx"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "error", err.Error())
		os.Exit(1)
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if cfg.Production() {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := dbx.Migrate(cfg.DatabaseURL, cfg.MigrationsDir); err != nil {
		logger.Error("migrate", "error", err.Error())
		os.Exit(1)
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database", "error", err.Error())
		os.Exit(1)
	}
	defer pool.Close()
	options, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		logger.Error("redis", "error", err.Error())
		os.Exit(1)
	}
	rdb := redis.NewClient(options)
	defer rdb.Close()
	logger.Info("worker started")
	app.New(cfg, pool, rdb, logger).Loop(ctx)
	logger.Info("worker stopped")
}
