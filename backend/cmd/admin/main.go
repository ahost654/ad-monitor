package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"adtrafficmonitor/internal/app"
	"adtrafficmonitor/internal/config"
	"adtrafficmonitor/internal/dbx"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: admin <bootstrap|migrate> [flags]")
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "error", err.Error())
		os.Exit(1)
	}
	if err := dbx.Migrate(cfg.DatabaseURL, cfg.MigrationsDir); err != nil {
		slog.Error("migrate", "error", err.Error())
		os.Exit(1)
	}
	if os.Args[1] == "migrate" {
		fmt.Println("migrations applied")
		return
	}
	if os.Args[1] != "bootstrap" {
		fmt.Fprintln(os.Stderr, "usage: admin <bootstrap|migrate> [flags]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("bootstrap", flag.ExitOnError)
	email := fs.String("email", "", "administrator email")
	password := fs.String("password", "", "administrator password")
	name := fs.String("name", "Administrator", "display name")
	_ = fs.Parse(os.Args[2:])
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database", "error", err.Error())
		os.Exit(1)
	}
	defer pool.Close()
	options, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		slog.Error("redis", "error", err.Error())
		os.Exit(1)
	}
	rdb := redis.NewClient(options)
	defer rdb.Close()
	user, err := app.New(cfg, pool, rdb, slog.Default()).BootstrapAdmin(ctx, *email, *password, *name)
	if err != nil {
		slog.Error("bootstrap", "error", err.Error())
		os.Exit(1)
	}
	fmt.Printf("administrator %s created\n", user.Email)
	if cfg.Production() {
		fmt.Println("enable TOTP before using administrator routes in production")
	}
}
