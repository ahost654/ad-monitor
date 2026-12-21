package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"adtrafficmonitor/internal/billing"
	"adtrafficmonitor/internal/config"
	"adtrafficmonitor/internal/crawlers"
	"adtrafficmonitor/internal/geoip"
)

const (
	SessionCookie = "atm_session"
	CSRFCookie    = "atm_csrf"
)

// Error is a safe client-facing failure.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func fail(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// User is a customer or administrator account.
type User struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	DisplayName     string     `json:"display_name"`
	Role            string     `json:"role"`
	Status          string     `json:"status"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	TOTPEnabled     bool       `json:"totp_enabled"`
	CreatedAt       time.Time  `json:"created_at"`
}

// Plan is a purchasable subscription combination.
type Plan struct {
	ID              uuid.UUID `json:"id"`
	Code            string    `json:"code"`
	DisplayName     string    `json:"display_name"`
	Duration        string    `json:"duration"`
	DurationSeconds int       `json:"duration_seconds"`
	CampaignLimit   *int32    `json:"campaign_limit"`
	PriceMicro      int64     `json:"price_micro"`
	Enabled         bool      `json:"enabled"`
	DisplayOrder    int       `json:"display_order"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Subscription is the caller's current entitlement snapshot.
type Subscription struct {
	ID                     uuid.UUID  `json:"id"`
	PlanID                 *uuid.UUID `json:"plan_id"`
	Status                 string     `json:"status"`
	CampaignLimit          *int32     `json:"campaign_limit"`
	DurationSeconds        int        `json:"duration_seconds"`
	PriceMicro             int64      `json:"price_micro"`
	PlanName               string     `json:"plan_name"`
	StartsAt               *time.Time `json:"starts_at"`
	ExpiresAt              *time.Time `json:"expires_at"`
	PendingPlanName        string     `json:"pending_plan_name,omitempty"`
	PendingCampaignLimit   *int32     `json:"pending_campaign_limit"`
	PendingDurationSeconds *int32     `json:"pending_duration_seconds"`
	PendingStartsAt        *time.Time `json:"pending_starts_at"`
	Source                 string     `json:"source"`
	CreatedAt              time.Time  `json:"created_at"`
}

// Campaign is a customer routing record.
type Campaign struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	PublicID       string    `json:"public_id"`
	Name           string    `json:"name"`
	WebsiteURL     string    `json:"website_url"`
	DestinationURL string    `json:"destination_url"`
	Status         string    `json:"status"`
	Visits         int64     `json:"visits"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Invoice is a USDT checkout.
type Invoice struct {
	ID             uuid.UUID       `json:"id"`
	UserID         uuid.UUID       `json:"user_id"`
	PlanID         *uuid.UUID      `json:"plan_id"`
	Status         string          `json:"status"`
	AmountMicro    int64           `json:"amount_micro"`
	ReceivedMicro  int64           `json:"received_micro"`
	Network        string          `json:"network"`
	TokenContract  string          `json:"token_contract"`
	DepositAddress string          `json:"deposit_address"`
	ExpiresAt      time.Time       `json:"expires_at"`
	PlanSnapshot   json.RawMessage `json:"plan_snapshot"`
	ConfirmedAt    *time.Time      `json:"confirmed_at"`
	CreatedAt      time.Time       `json:"created_at"`
	Transactions   []ChainTx       `json:"transactions,omitempty"`
}

// ChainTx is a normalized blockchain event stored by the worker.
type ChainTx struct {
	ID            uuid.UUID `json:"id"`
	TxID          string    `json:"tx_id"`
	AmountMicro   int64     `json:"amount_micro"`
	Confirmations int       `json:"confirmations"`
	Success       bool      `json:"success"`
	Removed       bool      `json:"removed"`
	BlockTime     time.Time `json:"block_time"`
}

// Session is the raw cookie material returned once at login.
type Session struct {
	Token string
	CSRF  string
	User  User
}

// Service coordinates persistence, redis, GeoIP lookup, crawler verification, and domain rules.
type Service struct {
	cfg             config.Config
	pool            *pgxpool.Pool
	redis           *redis.Client
	log             *slog.Logger
	geoLookup       geoip.Lookup
	crawlerVerifier *crawlers.Verifier
}

func New(cfg config.Config, pool *pgxpool.Pool, rdb *redis.Client, log *slog.Logger) *Service {
	lookup, err := geoip.Open(cfg.GeoIPDBPath)
	if err != nil {
		if log != nil {
			log.Warn("geoip load failed; falling back to embedded database", "path", cfg.GeoIPDBPath, "error", err.Error())
		}
		lookup, _ = geoip.OpenEmbedded()
	}
	return &Service{
		cfg:             cfg,
		pool:            pool,
		redis:           rdb,
		log:             log,
		geoLookup:       lookup,
		crawlerVerifier: crawlers.NewVerifier(cfg.CrawlerFCrDNS),
	}
}

// SetCrawlerVerifier overrides the crawler verifier (primarily for tests).
func (s *Service) SetCrawlerVerifier(v *crawlers.Verifier) {
	s.crawlerVerifier = v
}

// SetGeoLookup overrides the active local GeoIP database (primarily for tests).
func (s *Service) SetGeoLookup(lookup geoip.Lookup) {
	s.geoLookup = lookup
}

// GeoEntryCount returns the number of entries loaded in the local GeoIP database.
func (s *Service) GeoEntryCount() int {
	if s.geoLookup == nil {
		return 0
	}
	return s.geoLookup.EntryCount()
}

func (s *Service) Config() config.Config { return s.cfg }

type q interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (s *Service) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) audit(ctx context.Context, db q, actor *uuid.UUID, action, targetType, targetID, ipHash string, meta map[string]any) error {
	if meta == nil {
		meta = map[string]any{}
	}
	raw, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		INSERT INTO audit_logs (actor_id, action, target_type, target_id, metadata, ip_hash)
		VALUES ($1, $2, $3, $4, $5, $6)`, actor, action, targetType, targetID, raw, ipHash)
	return err
}

func (s *Service) allow(ctx context.Context, key string, limit int, window time.Duration) error {
	if limit <= 0 {
		limit = 10
	}
	count, err := s.redis.Incr(ctx, "rl:"+key).Result()
	if err != nil {
		s.log.Error("rate limit", "error", err.Error())
		return fail(503, "unavailable", "Try again shortly")
	}
	if count == 1 {
		_ = s.redis.Expire(ctx, "rl:"+key, window).Err()
	}
	if count > int64(limit) {
		return fail(429, "rate_limited", "Too many requests. Try again shortly.")
	}
	return nil
}

func (s *Service) settingInt(ctx context.Context, key string, fallback int) int {
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key=$1`, key).Scan(&raw)
	if err != nil {
		return fallback
	}
	var n int
	if json.Unmarshal(raw, &n) != nil {
		return fallback
	}
	return n
}

func (s *Service) settingBool(ctx context.Context, key string) bool {
	return s.settingBoolDefault(ctx, key, false)
}

func (s *Service) settingBoolDefault(ctx context.Context, key string, fallback bool) bool {
	var raw []byte
	if err := s.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key=$1`, key).Scan(&raw); err != nil {
		return fallback
	}
	var v bool
	if json.Unmarshal(raw, &v) != nil {
		return fallback
	}
	return v
}

func (s *Service) settingString(ctx context.Context, key, fallback string) string {
	var raw []byte
	if err := s.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key=$1`, key).Scan(&raw); err != nil {
		return fallback
	}
	var v string
	if json.Unmarshal(raw, &v) != nil || v == "" {
		return fallback
	}
	return v
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func limitValue(v *int32) billing.Limit {
	if v == nil {
		return billing.Limit{Unlimited: true}
	}
	return billing.Limit{Max: int(*v)}
}

func scanLimit(v *int32) *int32 {
	if v == nil {
		return nil
	}
	n := *v
	return &n
}

// Maintenance reports the public maintenance flag.
func (s *Service) Maintenance(ctx context.Context) bool {
	return s.settingBool(ctx, "maintenance_mode")
}

// PublicSettings returns branding that is safe for the browser.
func (s *Service) PublicSettings(ctx context.Context) map[string]any {
	return map[string]any{
		"app_name":            s.settingString(ctx, "app_name", "Ad Traffic Monitor"),
		"support_email":       s.settingString(ctx, "support_email", "support@example.com"),
		"maintenance_mode":    s.settingBool(ctx, "maintenance_mode"),
		"payment_network":     s.cfg.PaymentNetwork,
		"payment_provider":    providerLabel(s.cfg),
		"token_symbol":        "USDT",
		"confirmation_policy": s.cfg.Confirmations,
	}
}

func providerLabel(cfg config.Config) string {
	if cfg.PaymentProvider == "mock" {
		return "simulated"
	}
	return cfg.PaymentProvider
}

// Ready pings PostgreSQL and Redis.
func (s *Service) Ready(ctx context.Context) error {
	if err := s.pool.Ping(ctx); err != nil {
		return err
	}
	return s.redis.Ping(ctx).Err()
}

func clientPrefix(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return "invalid"
	}
	return addr.String()
}
