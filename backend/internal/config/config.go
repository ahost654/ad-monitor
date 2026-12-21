package config

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"

	"adtrafficmonitor/internal/payments"
)

const (
	devSessionSecret = "dev-session-secret-change-me-32chars"
	devEncryptionKey = "dev-only-encryption-key-32bytes!"
)

// Config is the validated process configuration.
type Config struct {
	AppEnv           string
	AppURL           string
	APIPort          string
	DatabaseURL      string
	RedisURL         string
	SessionSecret    string
	EncryptionKey    []byte
	SMTPHost         string
	SMTPPort         int
	SMTPUsername     string
	SMTPPassword     string
	SMTPFrom         string
	PaymentProvider  string
	PaymentNetwork   string
	Confirmations    int
	WalletProvider   string
	TreasuryAddress  string
	TronAPIURL       string
	TronAPIKey       string
	USDTContract     string
	CORSOrigins       []string
	TrustedProxy      bool
	TrustedProxyCIDRs []string
	CookieSecure      bool
	MigrationsDir     string
	GeoIPDBPath       string
	CrawlerFCrDNS     bool
}

// Load reads environment variables and an optional .env file without overriding
// variables that are already set.
func Load() (Config, error) {
	loadDotEnv()
	cfg := Config{
		AppEnv:          getenv("APP_ENV", "development"),
		AppURL:          strings.TrimRight(os.Getenv("APP_URL"), "/"),
		APIPort:         getenv("API_PORT", "8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		RedisURL:        os.Getenv("REDIS_URL"),
		SessionSecret:   os.Getenv("SESSION_SECRET"),
		SMTPHost:        os.Getenv("SMTP_HOST"),
		SMTPUsername:    os.Getenv("SMTP_USERNAME"),
		SMTPPassword:    os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:        getenv("SMTP_FROM", "noreply@localhost"),
		PaymentProvider: getenv("PAYMENT_PROVIDER", "mock"),
		PaymentNetwork:  getenv("PAYMENT_NETWORK", "tron"),
		WalletProvider:  getenv("WALLET_PROVIDER", "mock"),
		TreasuryAddress: os.Getenv("TREASURY_ADDRESS"),
		TronAPIURL:      strings.TrimRight(getenv("TRON_API_URL", "https://api.trongrid.io"), "/"),
		TronAPIKey:      os.Getenv("TRON_API_KEY"),
		USDTContract:    getenv("USDT_CONTRACT", "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"),
		MigrationsDir:   os.Getenv("MIGRATIONS_DIR"),
		GeoIPDBPath:     os.Getenv("GEOIP_DB_PATH"),
		CrawlerFCrDNS:   strings.EqualFold(os.Getenv("CRAWLER_FCRDNS"), "true"),
	}
	port, err := strconv.Atoi(getenv("SMTP_PORT", "1025"))
	if err != nil {
		return Config{}, fmt.Errorf("SMTP_PORT: %w", err)
	}
	cfg.SMTPPort = port
	conf, err := strconv.Atoi(getenv("PAYMENT_CONFIRMATION_POLICY", "19"))
	if err != nil || conf < 1 {
		return Config{}, fmt.Errorf("PAYMENT_CONFIRMATION_POLICY must be a positive integer")
	}
	cfg.Confirmations = conf
	cfg.TrustedProxy = strings.EqualFold(os.Getenv("TRUSTED_PROXY"), "true")
	for _, entry := range strings.Split(os.Getenv("TRUSTED_PROXY_CIDRS"), ",") {
		entry = strings.TrimSpace(entry)
		if entry != "" {
			cfg.TrustedProxyCIDRs = append(cfg.TrustedProxyCIDRs, entry)
		}
	}
	rawKey := os.Getenv("ENCRYPTION_KEY")
	key, err := base64.StdEncoding.DecodeString(rawKey)
	if err != nil || len(key) != 32 {
		return Config{}, fmt.Errorf("ENCRYPTION_KEY must be base64 for exactly 32 bytes")
	}
	cfg.EncryptionKey = key
	for _, origin := range strings.Split(os.Getenv("CORS_ORIGINS"), ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, origin)
		}
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (cfg *Config) validate() error {
	if cfg.DatabaseURL == "" || cfg.RedisURL == "" || cfg.AppURL == "" {
		return fmt.Errorf("DATABASE_URL, REDIS_URL, and APP_URL are required")
	}
	if len(cfg.SessionSecret) < 32 {
		return fmt.Errorf("SESSION_SECRET must be at least 32 characters")
	}
	switch cfg.AppEnv {
	case "development", "test", "production":
	default:
		return fmt.Errorf("APP_ENV must be development, test, or production")
	}
	switch cfg.PaymentProvider {
	case "mock", "tron":
	default:
		return fmt.Errorf("PAYMENT_PROVIDER must be mock or tron")
	}
	switch cfg.WalletProvider {
	case "mock", "watch":
	default:
		return fmt.Errorf("WALLET_PROVIDER must be mock or watch")
	}
	if cfg.PaymentNetwork != "tron" {
		return fmt.Errorf("PAYMENT_NETWORK must be tron")
	}
	if cfg.USDTContract == "" || !payments.ValidateTronAddress(cfg.USDTContract) {
		return fmt.Errorf("USDT_CONTRACT must be a valid TRON address")
	}
	if cfg.TreasuryAddress != "" && !payments.ValidateTronAddress(cfg.TreasuryAddress) {
		return fmt.Errorf("TREASURY_ADDRESS must be a valid TRON address")
	}
	if cfg.AppEnv == "production" {
		if cfg.PaymentProvider == "mock" || cfg.WalletProvider == "mock" {
			return fmt.Errorf("production rejects mock payment and wallet providers")
		}
		if !strings.HasPrefix(cfg.AppURL, "https://") {
			return fmt.Errorf("production APP_URL must use https")
		}
		if !strings.HasPrefix(cfg.TronAPIURL, "https://") {
			return fmt.Errorf("production TRON_API_URL must use https")
		}
		if cfg.SessionSecret == devSessionSecret || string(cfg.EncryptionKey) == devEncryptionKey {
			return fmt.Errorf("production rejects development secrets")
		}
		if cfg.SMTPHost == "" {
			return fmt.Errorf("production SMTP_HOST is required")
		}
		if cfg.TronAPIKey == "" {
			return fmt.Errorf("production TRON_API_KEY is required")
		}
		cfg.CookieSecure = true
	}
	return nil
}

// Production returns true when the process is running as production.
func (cfg Config) Production() bool { return cfg.AppEnv == "production" }

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadDotEnv() {
	for _, path := range []string{".env", "../.env"} {
		file, err := os.Open(path)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			value = strings.Trim(strings.TrimSpace(value), `"'`)
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, value)
			}
		}
		file.Close()
		return
	}
}
