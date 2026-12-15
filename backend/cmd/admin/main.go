package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"adtrafficmonitor/internal/app"
	"adtrafficmonitor/internal/config"
	"adtrafficmonitor/internal/dbx"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: admin <bootstrap|migrate|import-wallets> [flags]")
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
	svc := app.New(cfg, pool, rdb, slog.Default())

	switch os.Args[1] {
	case "bootstrap":
		fs := flag.NewFlagSet("bootstrap", flag.ExitOnError)
		email := fs.String("email", "", "administrator email")
		password := fs.String("password", "", "administrator password")
		name := fs.String("name", "Administrator", "display name")
		_ = fs.Parse(os.Args[2:])
		user, err := svc.BootstrapAdmin(ctx, *email, *password, *name)
		if err != nil {
			slog.Error("bootstrap", "error", err.Error())
			os.Exit(1)
		}
		fmt.Printf("administrator %s created\n", user.Email)
		if cfg.Production() {
			fmt.Println("enable TOTP before using administrator routes in production")
		}
	case "import-wallets":
		fs := flag.NewFlagSet("import-wallets", flag.ExitOnError)
		addressesCSV := fs.String("addresses", "", "comma-separated watch-only TRON addresses")
		_ = fs.Parse(os.Args[2:])
		raw := strings.Split(*addressesCSV, ",")
		inserted, err := svc.ImportAddresses(ctx, uuid.Nil, raw)
		if err != nil {
			slog.Error("import-wallets", "error", err.Error())
			os.Exit(1)
		}
		fmt.Printf("imported %d watch-only %s addresses\n", inserted, cfg.PaymentNetwork)
	default:
		fmt.Fprintln(os.Stderr, "usage: admin <bootstrap|migrate|import-wallets> [flags]")
		os.Exit(2)
	}
}
