package config

import (
	"testing"
)

func TestProductionRejectsMockProvider(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_URL", "https://example.com")
	t.Setenv("DATABASE_URL", "postgres://atm:atm@localhost:5432/atm")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("SESSION_SECRET", "production-session-secret-value-32")
	t.Setenv("ENCRYPTION_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	t.Setenv("PAYMENT_PROVIDER", "mock")
	t.Setenv("WALLET_PROVIDER", "watch")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("TRON_API_KEY", "test-key")
	if _, err := Load(); err == nil {
		t.Fatal("expected production to reject the mock payment provider")
	}
}

func TestDevelopmentAcceptsExampleFileShape(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_URL", "http://localhost:5173")
	t.Setenv("DATABASE_URL", "postgres://atm:atm@localhost:5432/atm?sslmode=disable")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("SESSION_SECRET", devSessionSecret)
	t.Setenv("ENCRYPTION_KEY", "ZGV2LW9ubHktZW5jcnlwdGlvbi1rZXktMzJieXRlcyE=")
	t.Setenv("PAYMENT_PROVIDER", "mock")
	t.Setenv("WALLET_PROVIDER", "mock")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.EncryptionKey) != 32 {
		t.Fatalf("key length %d", len(cfg.EncryptionKey))
	}
	if cfg.CookieSecure {
		t.Fatal("development cookies are not marked secure")
	}
}

func TestProductionAcceptsValidTronConfigAndRejectsInvalid(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_URL", "https://example.com")
	t.Setenv("DATABASE_URL", "postgres://atm:atm@localhost:5432/atm")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("SESSION_SECRET", "production-session-secret-value-32")
	t.Setenv("ENCRYPTION_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	t.Setenv("PAYMENT_PROVIDER", "tron")
	t.Setenv("WALLET_PROVIDER", "watch")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("TRON_API_URL", "https://api.trongrid.io")
	t.Setenv("TRON_API_KEY", "test-key")
	t.Setenv("USDT_CONTRACT", "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t")
	t.Setenv("TREASURY_ADDRESS", "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected valid production config, got %v", err)
	}
	if !cfg.CookieSecure {
		t.Fatal("expected production cookies to be secure")
	}

	t.Setenv("USDT_CONTRACT", "TInvalidChecksum000000000000000000")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid USDT_CONTRACT to fail")
	}
}
