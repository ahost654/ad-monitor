package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"adtrafficmonitor/internal/app"
	"adtrafficmonitor/internal/config"
	"adtrafficmonitor/internal/dbx"
	"adtrafficmonitor/internal/httpapi"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "error", err.Error())
		os.Exit(1)
	}
	logger := newLogger(cfg.Production())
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
	service := app.New(cfg, pool, rdb, logger)
	server := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           httpapi.New(service, cfg, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		logger.Info("api listening", "port", cfg.APIPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server", "error", err.Error())
			stop()
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
}

func newLogger(production bool) *slog.Logger {
	if production {
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}
