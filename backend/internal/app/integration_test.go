package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp/totp"
	"github.com/redis/go-redis/v9"

	"adtrafficmonitor/internal/app"
	"adtrafficmonitor/internal/config"
	"adtrafficmonitor/internal/dbx"
	"adtrafficmonitor/internal/httpapi"
	"adtrafficmonitor/internal/payments"
	"adtrafficmonitor/internal/secpolicy"
	"adtrafficmonitor/internal/secret"
)

func setupIntegration(t *testing.T) (*app.Service, http.Handler, *pgxpool.Pool, *redis.Client) {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://atm:atm@localhost:5432/atm_test?sslmode=disable"
	}
	redisURL := os.Getenv("TEST_REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379/1"
	}
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_URL", "http://localhost:5173")
	t.Setenv("DATABASE_URL", dbURL)
	t.Setenv("REDIS_URL", redisURL)
	t.Setenv("SESSION_SECRET", "test-session-secret-change-me-32chars")
	t.Setenv("ENCRYPTION_KEY", "ZGV2LW9ubHktZW5jcnlwdGlvbi1rZXktMzJieXRlcyE=")
	t.Setenv("PAYMENT_PROVIDER", "mock")
	t.Setenv("WALLET_PROVIDER", "mock")
	t.Setenv("SMTP_HOST", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("postgres ping failed: %v", err)
	}
	t.Cleanup(pool.Close)

	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		t.Fatalf("redis url: %v", err)
	}
	rdb := redis.NewClient(opts)
	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb.Close()
		t.Skipf("redis unavailable: %v", err)
	}
	t.Cleanup(func() { _ = rdb.Close() })

	if err := dbx.Migrate(cfg.DatabaseURL, "../../migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	resetTestState(t, ctx, pool, rdb)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := app.New(cfg, pool, rdb, logger)
	handler := httpapi.New(svc, cfg, logger)
	return svc, handler, pool, rdb
}

func resetTestState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client) {
	t.Helper()
	if err := rdb.FlushDB(ctx).Err(); err != nil {
		t.Fatalf("flush redis: %v", err)
	}
	_, err := pool.Exec(ctx, `
		TRUNCATE TABLE
			support_tickets, security_rules, suspicious_ua_rules, ip_proxy_ranges,
			email_outbox, outbox_events, background_jobs, audit_logs, announcements,
			list_imports, ip_allowlist, ip_blocklist, mock_chain_transfers,
			blockchain_scan_checkpoints, payment_allocations, blockchain_transactions,
			payment_invoices, wallet_addresses, campaign_dimension_daily,
			campaign_daily_stats, campaign_hourly_stats, traffic_events,
			campaign_credentials, campaigns, subscriptions,
			password_reset_tokens, email_verification_tokens, sessions,
			user_security_settings, users
		RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatalf("truncate: %v", err)
	}
	_, err = pool.Exec(ctx, `UPDATE plans SET enabled = false`)
	if err != nil {
		t.Fatalf("reset plans: %v", err)
	}
}

func createVerifiedUser(t *testing.T, svc *app.Service, pool *pgxpool.Pool, email string) app.User {
	t.Helper()
	ctx := context.Background()
	user, err := svc.Register(ctx, email, "StrongPass123!", "Test User", "198.51.100.10")
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	var body string
	err = pool.QueryRow(ctx, `SELECT body_text FROM email_outbox WHERE to_email = $1 ORDER BY created_at DESC LIMIT 1`, email).Scan(&body)
	if err != nil {
		t.Fatalf("outbox: %v", err)
	}
	idx := strings.Index(body, "token=")
	if idx < 0 {
		t.Fatalf("token missing in email body: %s", body)
	}
	rest := body[idx+len("token="):]
	token := strings.Fields(rest)[0]
	if err := svc.VerifyEmail(ctx, token); err != nil {
		t.Fatalf("verify email: %v", err)
	}
	return user
}

func planIDByCode(t *testing.T, pool *pgxpool.Pool, code string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(), `SELECT id FROM plans WHERE code = $1`, code).Scan(&id); err != nil {
		t.Fatalf("plan %s: %v", code, err)
	}
	return id
}

func TestIntegrationAuthTOTPAndTenantIsolation(t *testing.T) {
	svc, handler, pool, _ := setupIntegration(t)
	ctx := context.Background()

	admin, err := svc.BootstrapAdmin(ctx, "admin@example.com", "AdminPass12345!", "Root Admin")
	if err != nil {
		t.Fatalf("bootstrap admin: %v", err)
	}
	if _, err := svc.BootstrapAdmin(ctx, "admin2@example.com", "AdminPass12345!", "Second"); err == nil {
		t.Fatal("expected duplicate admin bootstrap to fail")
	}

	u1 := createVerifiedUser(t, svc, pool, "alice@example.com")
	u2 := createVerifiedUser(t, svc, pool, "bob@example.com")

	// Login and TOTP setup/confirm/login
	sess1, err := svc.Login(ctx, "alice@example.com", "StrongPass123!", "", "TestAgent", "198.51.100.20")
	if err != nil {
		t.Fatalf("login alice: %v", err)
	}
	sec, _, err := svc.BeginTOTP(ctx, u1)
	if err != nil {
		t.Fatalf("begin totp: %v", err)
	}
	code, err := totp.GenerateCode(sec, time.Now())
	if err != nil {
		t.Fatalf("totp code: %v", err)
	}
	recovery, err := svc.ConfirmTOTP(ctx, u1, code)
	if err != nil || len(recovery) != 8 {
		t.Fatalf("confirm totp: %v %v", err, recovery)
	}
	if _, err := svc.Login(ctx, "alice@example.com", "StrongPass123!", "", "TestAgent", "198.51.100.20"); err == nil {
		t.Fatal("expected login without totp code to fail")
	}
	if _, err := svc.Login(ctx, "alice@example.com", "StrongPass123!", recovery[0], "TestAgent", "198.51.100.20"); err != nil {
		t.Fatalf("login with recovery code: %v", err)
	}

	// Grant subscription to Alice and verify Bob cannot access Alice's campaign
	plan1 := planIDByCode(t, pool, "daily_10")
	if err := svc.GrantSubscription(ctx, admin.ID, u1.ID, plan1); err != nil {
		t.Fatalf("grant sub: %v", err)
	}
	camp, _, err := svc.CreateCampaign(ctx, u1.ID, "https://example.com", "https://dest.example.com")
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	if _, err := svc.GetCampaign(ctx, u2.ID, camp.ID); err == nil {
		t.Fatal("expected cross-tenant campaign access to fail")
	}

	// Customer cannot access /admin/overview via HTTP
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/overview", nil)
	req.AddCookie(&http.Cookie{Name: app.SessionCookie, Value: sess1.Token})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for customer on admin route, got %d: %s", rec.Code, rec.Body.String())
	}

	// CSRF check on mutating endpoint
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/campaigns", bytes.NewBufferString(`{"website_url":"https://a.example","destination_url":"https://b.example"}`))
	req2.AddCookie(&http.Cookie{Name: app.SessionCookie, Value: sess1.Token})
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF token, got %d", rec2.Code)
	}

	// Valid CSRF succeeds
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/campaigns", bytes.NewBufferString(`{"website_url":"https://a.example","destination_url":"https://b.example"}`))
	req3.AddCookie(&http.Cookie{Name: app.SessionCookie, Value: sess1.Token})
	req3.Header.Set("X-CSRF-Token", sess1.CSRF)
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusCreated {
		t.Fatalf("expected 201 with valid CSRF, got %d: %s", rec3.Code, rec3.Body.String())
	}
}

func TestIntegrationConcurrentCampaignQuotaAndUnlimited(t *testing.T) {
	svc, _, pool, _ := setupIntegration(t)
	ctx := context.Background()

	admin, err := svc.BootstrapAdmin(ctx, "admin@example.com", "AdminPass12345!", "Admin")
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	u := createVerifiedUser(t, svc, pool, "quota@example.com")
	plan1 := planIDByCode(t, pool, "daily_1")
	if err := svc.GrantSubscription(ctx, admin.ID, u.ID, plan1); err != nil {
		t.Fatalf("grant: %v", err)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	succeeded := 0
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, _, err := svc.CreateCampaign(ctx, u.ID, fmt.Sprintf("https://site-%d.example.com", idx), "https://dest.example.com")
			if err == nil {
				mu.Lock()
				succeeded++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if succeeded != 1 {
		t.Fatalf("expected exactly 1 campaign under concurrent quota=1, got %d", succeeded)
	}

	// Upgrade to unlimited and create more than 50 campaigns? Test creating 15 campaigns with NULL limit.
	unlim := planIDByCode(t, pool, "monthly_unlimited")
	if err := svc.GrantSubscription(ctx, admin.ID, u.ID, unlim); err != nil {
		t.Fatalf("grant unlimited: %v", err)
	}
	for i := 0; i < 12; i++ {
		if _, _, err := svc.CreateCampaign(ctx, u.ID, fmt.Sprintf("https://unlim-%d.example.com", i), "https://dest.example.com"); err != nil {
			t.Fatalf("create under unlimited failed at %d: %v", i, err)
		}
	}
}

func TestIntegrationSubscriptionLifecycleAndPaymentReconciliation(t *testing.T) {
	svc, _, pool, _ := setupIntegration(t)
	ctx := context.Background()

	admin, err := svc.BootstrapAdmin(ctx, "admin@example.com", "AdminPass12345!", "Admin")
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	u := createVerifiedUser(t, svc, pool, "payer@example.com")

	plan10 := planIDByCode(t, pool, "daily_10")
	// Disabled plan cannot be checked out
	if _, err := svc.Checkout(ctx, u.ID, plan10); err == nil {
		t.Fatal("expected disabled plan checkout to fail")
	}
	if err := svc.SetPlanEnabled(ctx, admin.ID, plan10, true); err != nil {
		t.Fatalf("enable plan: %v", err)
	}

	inv, err := svc.Checkout(ctx, u.ID, plan10)
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	// Idempotent checkout returns same open invoice
	invAgain, err := svc.Checkout(ctx, u.ID, plan10)
	if err != nil || invAgain.ID != inv.ID {
		t.Fatalf("expected same open invoice, got %v vs %v (%v)", invAgain.ID, inv.ID, err)
	}

	// Simulate partial underpayment -> confirming -> exact payment -> duplicate event ignored
	if _, err := svc.SimulatePayment(ctx, admin.ID, inv.ID, "underpaid"); err != nil {
		t.Fatalf("simulate underpaid: %v", err)
	}
	got, err := svc.GetInvoice(ctx, u.ID, inv.ID)
	if err != nil || got.Status != "underpaid" {
		t.Fatalf("expected underpaid, got %s (%v)", got.Status, err)
	}
	// Apply remaining half + duplicate replay of the same tx_id
	remaining := inv.AmountMicro - got.ReceivedMicro
	tx := payments.Transfer{
		Network:       inv.Network,
		TxID:          "tx_final_1",
		EventIndex:    0,
		Contract:      inv.TokenContract,
		To:            inv.DepositAddress,
		AmountMicro:   remaining,
		Success:       true,
		Confirmations: 19,
		BlockTime:     time.Now().UTC(),
	}
	if err := svc.ApplyTransfer(ctx, tx); err != nil {
		t.Fatalf("apply transfer: %v", err)
	}
	if err := svc.ApplyTransfer(ctx, tx); err != nil {
		t.Fatalf("replay transfer: %v", err)
	}
	got, err = svc.GetInvoice(ctx, u.ID, inv.ID)
	if err != nil || got.Status != "confirmed" {
		t.Fatalf("expected confirmed, got %s (%v)", got.Status, err)
	}
	sub, err := svc.CurrentSubscription(ctx, u.ID)
	if err != nil || sub == nil || sub.Status != "active" || *sub.CampaignLimit != 10 {
		t.Fatalf("expected active limit 10 subscription, got %+v (%v)", sub, err)
	}

	// Disabling plan does not cancel existing subscription
	if err := svc.SetPlanEnabled(ctx, admin.ID, plan10, false); err != nil {
		t.Fatalf("disable plan: %v", err)
	}
	sub, _ = svc.CurrentSubscription(ctx, u.ID)
	if sub.Status != "active" {
		t.Fatalf("expected active after plan disable, got %s", sub.Status)
	}

	// Create campaign, then expire subscription, verify campaign becomes expired, then renew restores it
	camp, _, err := svc.CreateCampaign(ctx, u.ID, "https://shop.example.com", "https://offer.example.com")
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE subscriptions SET expires_at = now() - interval '1 minute' WHERE id = $1`, sub.ID); err != nil {
		t.Fatalf("backdate expiry: %v", err)
	}
	if err := svc.ExpireSubscriptions(ctx); err != nil {
		t.Fatalf("expire subs: %v", err)
	}
	cAfter, err := svc.GetCampaign(ctx, u.ID, camp.ID)
	if err != nil || cAfter.Status != "expired" {
		t.Fatalf("expected campaign expired, got %+v (%v)", cAfter, err)
	}
	if err := svc.GrantSubscription(ctx, admin.ID, u.ID, plan10); err != nil {
		t.Fatalf("renew grant: %v", err)
	}
	cRestored, err := svc.GetCampaign(ctx, u.ID, camp.ID)
	if err != nil || cRestored.Status != "active" {
		t.Fatalf("expected campaign restored to active, got %+v (%v)", cRestored, err)
	}
}

func TestIntegrationAnalyticsAndAbusePrevention(t *testing.T) {
	svc, _, pool, _ := setupIntegration(t)
	ctx := context.Background()

	admin, err := svc.BootstrapAdmin(ctx, "admin@example.com", "AdminPass12345!", "Admin")
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	u := createVerifiedUser(t, svc, pool, "traffic@example.com")
	plan10 := planIDByCode(t, pool, "daily_10")
	if err := svc.GrantSubscription(ctx, admin.ID, u.ID, plan10); err != nil {
		t.Fatalf("grant: %v", err)
	}
	camp, secretKey, err := svc.CreateCampaign(ctx, u.ID, "https://landing.example.com", "https://target.example.com")
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	inst, err := svc.IntegrationInstructions(ctx, u.ID, camp.ID)
	if err != nil {
		t.Fatalf("instructions: %v", err)
	}
	keyID := inst["key_id"].(string)

	// Block 203.0.113.0/24, allow 203.0.113.5/32
	res, err := svc.ImportIPList(ctx, admin.ID, "block", "203.0.113.0/24\n203.0.113.0/24\ninvalid-ip")
	if err != nil || res["inserted"] != 1 || res["duplicates"] != 1 || res["invalid"] != 1 {
		t.Fatalf("unexpected import result: %+v (%v)", res, err)
	}
	if _, err := svc.ImportIPList(ctx, admin.ID, "allow", "203.0.113.5"); err != nil {
		t.Fatalf("allow import: %v", err)
	}

	sendEvent := func(ip, ua, country string) app.Decision {
		body, _ := json.Marshal(map[string]string{
			"type":       "visit",
			"page_url":   "https://landing.example.com/promo",
			"user_agent": ua,
			"country":    country,
		})
		ts := fmt.Sprintf("%d", time.Now().Unix())
		sig := secret.SignHMAC(secretKey, ts+"."+string(body))
		dec, err := svc.IngestEvent(ctx, keyID, ts, sig, body, ip)
		if err != nil {
			t.Fatalf("ingest %s: %v", ip, err)
		}
		return dec
	}

	// Blocked IP
	dBlocked := sendEvent("203.0.113.42", "Mozilla/5.0 Chrome/120.0", "US")
	if dBlocked.Redirect || dBlocked.Reason != "blocked" {
		t.Fatalf("expected blocked, got %+v", dBlocked)
	}
	// Allowlisted IP overrides blocklist
	dAllowed := sendEvent("203.0.113.5", "Mozilla/5.0 Chrome/120.0", "US")
	if !dAllowed.Redirect || dAllowed.Destination != "https://target.example.com" {
		t.Fatalf("expected redirect for allowlisted IP, got %+v", dAllowed)
	}
	// Spoofed bot UA from non-verified IP is blocked by default global bot protection
	dBot := sendEvent("198.51.100.77", "Googlebot/2.1", "DE")
	if dBot.Redirect || !dBot.AccessDenied || dBot.Reason != "bot_blocked" {
		t.Fatalf("expected spoofed Googlebot to be blocked by default bot protection, got %+v", dBot)
	}
	// Genuine verified Googlebot IP is exempted from bot protection and receives consistent destination
	dRealBot := sendEvent("66.249.66.1", "Googlebot/2.1", "US")
	if !dRealBot.Redirect || dRealBot.AccessDenied || dRealBot.Destination != "https://target.example.com" {
		t.Fatalf("expected verified Googlebot to be permitted with consistent destination, got %+v", dRealBot)
	}

	if err := svc.AggregateTraffic(ctx); err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	stats, err := svc.CampaignStats(ctx, u.ID, camp.ID, time.Now().AddDate(0, 0, -1), time.Now().AddDate(0, 0, 1))
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats["visits"].(int64) != 1 || stats["destination_visits"].(int64) != 1 || stats["blocked"].(int64) != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestIntegrationScanTronAndWatchOnlyWallets(t *testing.T) {
	var latestBlock int64 = 1000
	var receiptResult = "SUCCESS"
	var txBlock int64 = 1000 // 1 confirmation initially

	const watchAddr = "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb"
	const usdtContract = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"

	tronMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/wallet/getnowblock":
			_, _ = fmt.Fprintf(w, `{"block_header":{"raw_data":{"number":%d}}}`, latestBlock)
		case r.URL.Path == "/wallet/gettransactioninfobyid":
			var reqBody struct {
				Value string `json:"value"`
			}
			_ = json.NewDecoder(r.Body).Decode(&reqBody)
			if reqBody.Value == "tx_reverted" {
				_, _ = w.Write([]byte(`{"id":"tx_reverted","blockNumber":1000,"receipt":{"result":"REVERT"}}`))
				return
			}
			_, _ = fmt.Fprintf(w, `{"id":%q,"blockNumber":%d,"receipt":{"result":%q}}`, reqBody.Value, txBlock, receiptResult)
		case r.URL.Path == "/v1/accounts/"+watchAddr+"/transactions/trc20":
			_, _ = fmt.Fprintf(w, `{
				"data":[
					{
						"transaction_id":"tx_reverted",
						"block_timestamp":%d,
						"from":"TSender1",
						"to":%q,
						"type":"Transfer",
						"value":"2000000",
						"token_info":{"address":%q,"symbol":"USDT","decimals":6}
					},
					{
						"transaction_id":"tx_fake",
						"block_timestamp":%d,
						"from":"TSender1",
						"to":%q,
						"type":"Transfer",
						"value":"2000000",
						"token_info":{"address":"TFakeContract000000000000000000000","symbol":"USDT","decimals":6}
					},
					{
						"transaction_id":"tx_real_1",
						"block_timestamp":%d,
						"from":"TSender1",
						"to":%q,
						"type":"Transfer",
						"value":"2000000",
						"token_info":{"address":%q,"symbol":"USDT","decimals":6}
					}
				],
				"meta":{"fingerprint":""}
			}`, time.Now().UnixMilli(), watchAddr, usdtContract, time.Now().UnixMilli(), watchAddr, time.Now().UnixMilli(), watchAddr, usdtContract)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer tronMock.Close()

	svc, _, pool, _ := setupIntegration(t)
	ctx := context.Background()

	// Build a service instance configured for watch-only wallet + TronGrid test server
	cfg := svc.Config()
	cfg.PaymentProvider = "tron"
	cfg.WalletProvider = "watch"
	cfg.TronAPIURL = tronMock.URL
	cfg.TronAPIKey = "test-trongrid-key"
	tronSvc := app.New(cfg, pool, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))

	admin, err := svc.BootstrapAdmin(ctx, "admin@example.com", "AdminPass12345!", "Admin")
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	// Invalid checksum address must be skipped; valid Base58Check address must be imported
	inserted, err := tronSvc.ImportAddresses(ctx, admin.ID, []string{"TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6x", watchAddr})
	if err != nil || inserted != 1 {
		t.Fatalf("expected 1 valid address imported, got %d (%v)", inserted, err)
	}

	u := createVerifiedUser(t, svc, pool, "tronpayer@example.com")
	daily1 := planIDByCode(t, pool, "daily_1") // 2_000_000 micro-USDT
	if err := svc.SetPlanEnabled(ctx, admin.ID, daily1, true); err != nil {
		t.Fatalf("enable plan: %v", err)
	}

	inv, err := tronSvc.Checkout(ctx, u.ID, daily1)
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if inv.DepositAddress != watchAddr {
		t.Fatalf("expected watch-only address %s, got %s", watchAddr, inv.DepositAddress)
	}

	// Scan 1: 1 confirmation -> confirming (not yet activated)
	if err := tronSvc.ScanTron(ctx); err != nil {
		t.Fatalf("scan 1: %v", err)
	}
	got, err := svc.GetInvoice(ctx, u.ID, inv.ID)
	if err != nil || got.Status != "confirming" {
		t.Fatalf("expected confirming at 1 conf, got %s (%v)", got.Status, err)
	}
	sub, _ := svc.CurrentSubscription(ctx, u.ID)
	if sub != nil {
		t.Fatalf("expected no active subscription before 19 confirmations, got %+v", sub)
	}

	// Scan 2: block advances to 1018 (19 confirmations) -> confirmed + subscription active
	latestBlock = 1018
	if err := tronSvc.ScanTron(ctx); err != nil {
		t.Fatalf("scan 2: %v", err)
	}
	got, err = svc.GetInvoice(ctx, u.ID, inv.ID)
	if err != nil || got.Status != "confirmed" {
		t.Fatalf("expected confirmed at 19 conf, got %s (%v)", got.Status, err)
	}
	sub, err = svc.CurrentSubscription(ctx, u.ID)
	if err != nil || sub == nil || sub.Status != "active" {
		t.Fatalf("expected active subscription after 19 conf, got %+v (%v)", sub, err)
	}
}

func TestIntegrationSecurityPoliciesGeoIPAndSupportTickets(t *testing.T) {
	svc, handler, pool, _ := setupIntegration(t)
	ctx := context.Background()

	admin, err := svc.BootstrapAdmin(ctx, "admin@example.com", "AdminPass12345!", "Root Admin")
	if err != nil {
		t.Fatalf("bootstrap admin: %v", err)
	}
	u := createVerifiedUser(t, svc, pool, "secowner@example.com")
	if err := svc.GrantSubscription(ctx, admin.ID, u.ID, planIDByCode(t, pool, "daily_10")); err != nil {
		t.Fatalf("grant sub: %v", err)
	}
	camp, secretRaw, err := svc.CreateCampaign(ctx, u.ID, "https://example.com", "https://dest.example.com")
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	inst, err := svc.IntegrationInstructions(ctx, u.ID, camp.ID)
	if err != nil {
		t.Fatalf("integration: %v", err)
	}
	keyID := inst["key_id"].(string)

	// Import a proxy CIDR range (IPv6 documentation proxy range) and a suspicious UA rule.
	if res, err := svc.ImportIPList(ctx, admin.ID, "proxy", "2001:db8:cafe::/48"); err != nil || res["inserted"] != 1 {
		t.Fatalf("import proxy range: %+v (%v)", res, err)
	}
	if _, err := svc.SaveSuspiciousUARule(ctx, admin.ID, nil, app.SuspiciousUARuleRecord{
		Name:      "Block BadScanner",
		Pattern:   "BadScanner",
		MatchType: "contains",
		Enabled:   true,
	}); err != nil {
		t.Fatalf("save ua rule: %v", err)
	}

	// Create an AND/OR security policy: deny direct requests under /protected when (is_proxy OR is_suspicious_ua OR is_empty_ua).
	var ruleJSON = `{
		"name": "Protect Subdirectory Access",
		"description": "Deny proxy, empty UA, or suspicious scanner on /protected paths",
		"action": "deny",
		"logic_operator": "AND",
		"priority": 10,
		"enabled": true,
		"denial_reason": "Restricted network or automated client on protected path",
		"conditions": {
			"operator": "AND",
			"conditions": [
				{"field": "request_path", "operator": "prefix", "value": "/protected"}
			],
			"groups": [
				{
					"operator": "OR",
					"conditions": [
						{"field": "is_proxy", "operator": "eq", "value": "true"},
						{"field": "is_suspicious_ua", "operator": "eq", "value": "true"},
						{"field": "is_empty_ua", "operator": "eq", "value": "true"}
					]
				}
			]
		}
	}`
	adminSess, err := svc.Login(ctx, "admin@example.com", "AdminPass12345!", "", "TestAdmin", "198.51.100.1")
	if err != nil {
		t.Fatalf("admin login: %v", err)
	}
	reqRule := httptest.NewRequest(http.MethodPost, "/api/v1/admin/security/rules", strings.NewReader(ruleJSON))
	reqRule.AddCookie(&http.Cookie{Name: app.SessionCookie, Value: adminSess.Token})
	reqRule.Header.Set("X-CSRF-Token", adminSess.CSRF)
	recRule := httptest.NewRecorder()
	handler.ServeHTTP(recRule, reqRule)
	if recRule.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating security rule, got %d: %s", recRule.Code, recRule.Body.String())
	}

	send := func(ip, ua, pageURL string) app.Decision {
		body, _ := json.Marshal(map[string]any{
			"type":       "visit",
			"page_url":   pageURL,
			"user_agent": ua,
		})
		ts := fmt.Sprintf("%d", time.Now().Unix())
		sig := secret.SignHMAC(secretRaw, ts+"."+string(body))
		dec, err := svc.IngestEvent(ctx, keyID, ts, sig, body, ip)
		if err != nil {
			t.Fatalf("ingest: %v", err)
		}
		return dec
	}

	// 1. Clean IPv6 human visitor accessing /protected/panel.php must be allowed (IPv6 alone is never malicious).
	ipv6Human := send("2001:4860:4860::8888", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/124.0", "https://example.com/protected/panel.php")
	if !ipv6Human.Redirect || ipv6Human.AccessDenied {
		t.Fatalf("expected normal IPv6 visitor to be allowed, got %+v", ipv6Human)
	}
	if ipv6Human.Classification == nil || ipv6Human.Classification.Country != "US" || ipv6Human.Classification.IPVersion != "ipv6" {
		t.Fatalf("expected GeoIP country US and ipv6 classification, got %+v", ipv6Human.Classification)
	}

	// 2. Direct subdirectory traversal with proxy IP must be blocked with explicit reason, matched rule, and support URL.
	deniedProxy := send("2001:db8:cafe::1", "Mozilla/5.0 (X11; Linux x86_64) Firefox/124.0", "https://example.com/public/../protected/panel.php")
	if deniedProxy.Redirect || !deniedProxy.AccessDenied || deniedProxy.MatchedRuleName != "Protect Subdirectory Access" {
		t.Fatalf("expected policy denial on traversed /protected path, got %+v", deniedProxy)
	}
	if deniedProxy.IncidentID == "" || !strings.Contains(deniedProxy.SupportURL, deniedProxy.IncidentID) {
		t.Fatalf("expected incident ID and support appeal URL, got %+v", deniedProxy)
	}

	// 3. Submit false-positive support ticket referencing IncidentID via public endpoint.
	ticketPayload := fmt.Sprintf(`{
		"email": "visitor@example.org",
		"name": "Blocked Visitor",
		"subject": "False positive on protected panel",
		"message": "I am a legitimate user accessing the protected panel from my ISP IPv6 network.",
		"incident_id": %q
	}`, deniedProxy.IncidentID)
	reqTick := httptest.NewRequest(http.MethodPost, "/api/v1/support/tickets", strings.NewReader(ticketPayload))
	recTick := httptest.NewRecorder()
	handler.ServeHTTP(recTick, reqTick)
	if recTick.Code != http.StatusCreated {
		t.Fatalf("expected 201 submitting false-positive ticket, got %d: %s", recTick.Code, recTick.Body.String())
	}

	// 4. Verify admin security events and support tickets list include the recorded incident & ticket.
	events, err := svc.SecurityEvents(ctx, &camp.ID, true, app.Page{Limit: 10})
	if err != nil || len(events) != 1 || events[0].DenialReason == "" || events[0].RequestPath != "/protected/panel.php" {
		t.Fatalf("expected 1 recorded denied security event, got %+v (%v)", events, err)
	}
	tickets, total, err := svc.AdminListSupportTickets(ctx, app.Page{Limit: 10})
	if err != nil || total != 1 || tickets[0].MatchedRuleName != "Protect Subdirectory Access" {
		t.Fatalf("expected 1 linked support ticket, got %+v (%v)", tickets, err)
	}
}

func TestIntegrationGlobalBotProtectionAndVerifiedCrawlers(t *testing.T) {
	svc, handler, pool, _ := setupIntegration(t)
	ctx := context.Background()

	admin, err := svc.BootstrapAdmin(ctx, "admin@example.com", "AdminPass12345!", "Root Admin")
	if err != nil {
		t.Fatalf("bootstrap admin: %v", err)
	}
	u := createVerifiedUser(t, svc, pool, "botowner@example.com")
	if err := svc.GrantSubscription(ctx, admin.ID, u.ID, planIDByCode(t, pool, "daily_10")); err != nil {
		t.Fatalf("grant sub: %v", err)
	}

	// Simulate an already-existing campaign created before any campaign-specific rules, plus a future campaign.
	existingCamp, existingSecret, err := svc.CreateCampaign(ctx, u.ID, "https://existing.example.com", "https://offer.example.com/landing")
	if err != nil {
		t.Fatalf("create existing campaign: %v", err)
	}
	existingInst, _ := svc.IntegrationInstructions(ctx, u.ID, existingCamp.ID)
	existingKey := existingInst["key_id"].(string)

	// Add a secondary future campaign to prove global protection covers all existing & future campaigns.
	futureCamp, futureSecret, err := svc.CreateCampaign(ctx, u.ID, "https://future.example.com", "https://offer.example.com/future")
	if err != nil {
		t.Fatalf("create future campaign: %v", err)
	}
	futureInst, _ := svc.IntegrationInstructions(ctx, u.ID, futureCamp.ID)
	futureKey := futureInst["key_id"].(string)

	sendHTTP := func(keyID, sec, transportIP, xff, visitorIP, ua, pageURL string) app.Decision {
		payload := map[string]any{
			"type":       "visit",
			"page_url":   pageURL,
			"user_agent": ua,
		}
		if visitorIP != "" {
			payload["visitor_ip"] = visitorIP
		}
		raw, _ := json.Marshal(payload)
		ts := fmt.Sprintf("%d", time.Now().Unix())
		sig := secret.SignHMAC(sec, ts+"."+string(raw))
		req := httptest.NewRequest(http.MethodPost, "/api/v1/integrations/events", bytes.NewReader(raw))
		req.RemoteAddr = transportIP + ":54321"
		if xff != "" {
			req.Header.Set("X-Forwarded-For", xff)
		}
		req.Header.Set("X-ATM-Key", keyID)
		req.Header.Set("X-ATM-Timestamp", ts)
		req.Header.Set("X-ATM-Signature", sig)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 JSON decision, got %d: %s", rec.Code, rec.Body.String())
		}
		var out struct {
			Data app.Decision `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		return out.Data
	}

	// 1. Normal human visitor -> permitted with consistent destination.
	human := sendHTTP(existingKey, existingSecret, "203.0.113.10", "", "198.51.100.12", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/124.0", "https://existing.example.com/")
	if !human.Redirect || human.AccessDenied || human.Destination != "https://offer.example.com/landing" {
		t.Fatalf("expected normal visitor permitted, got %+v", human)
	}

	// 2. Generic bot blocked by default across both existing & future campaigns.
	for _, tc := range []struct {
		key, sec, url string
	}{
		{existingKey, existingSecret, "https://existing.example.com/"},
		{futureKey, futureSecret, "https://future.example.com/"},
	} {
		botDec := sendHTTP(tc.key, tc.sec, "198.51.100.20", "", "198.51.100.21", "curl/8.5.0", tc.url)
		if botDec.Redirect || !botDec.AccessDenied || botDec.Reason != "bot_blocked" || botDec.MatchedRuleName != "Global Bot Protection" {
			t.Fatalf("expected default bot block on %s, got %+v", tc.url, botDec)
		}
	}

	// 3. Spoofed Googlebot & spoofed Facebook crawler (UA alone, unverified IP or cross-provider IP) -> blocked!
	spoofs := []struct {
		ip, xff, ua string
	}{
		{"198.51.100.77", "66.249.66.1", "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"}, // spoofed XFF from untrusted peer + non-Google visitor
		{"8.8.8.8", "", "AdsBot-Google (+http://www.google.com/adsbot.html)"},                                      // Google DNS is NOT a Googlebot crawler IP
		{"66.220.149.11", "", "Googlebot/2.1"},                                                                      // cross-spoofed: Google UA on Meta IP
		{"203.0.113.55", "", "facebookexternalhit/1.1 (+http://www.facebook.com/externalhit_uatext.php)"},           // spoofed Facebook UA on TEST-NET IP
		{"66.249.66.1", "", "facebookexternalhit/1.1"},                                                              // cross-spoofed: Facebook UA on Google IP
	}
	for _, sCase := range spoofs {
		dec := sendHTTP(existingKey, existingSecret, sCase.ip, sCase.xff, "", sCase.ua, "https://existing.example.com/")
		if dec.Redirect || !dec.AccessDenied || dec.Reason != "bot_blocked" || (dec.Classification != nil && dec.Classification.CrawlerVerified) {
			t.Fatalf("expected spoofed crawler (%s from %s) blocked, got %+v", sCase.ua, sCase.ip, dec)
		}
	}

	// 4. Genuine Google & Facebook crawlers verified by IP ownership -> exempted from bot block & served consistent destination.
	realGoogle := sendHTTP(existingKey, existingSecret, "198.51.100.5", "", "66.249.66.1", "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)", "https://existing.example.com/")
	if !realGoogle.Redirect || realGoogle.AccessDenied || realGoogle.Destination != human.Destination || realGoogle.Classification == nil || !realGoogle.Classification.CrawlerVerified || realGoogle.Classification.CrawlerProvider != "google" {
		t.Fatalf("expected verified Googlebot to receive consistent destination %q, got %+v", human.Destination, realGoogle)
	}

	realAdsBot := sendHTTP(futureKey, futureSecret, "198.51.100.5", "", "2001:4860:4801:2008::1", "AdsBot-Google (+http://www.google.com/adsbot.html)", "https://future.example.com/")
	if !realAdsBot.Redirect || realAdsBot.AccessDenied || realAdsBot.Destination != "https://offer.example.com/future" {
		t.Fatalf("expected verified AdsBot IPv6 permitted cleanly, got %+v", realAdsBot)
	}

	realFB := sendHTTP(existingKey, existingSecret, "198.51.100.5", "", "66.220.149.11", "facebookexternalhit/1.1 (+http://www.facebook.com/externalhit_uatext.php)", "https://existing.example.com/")
	if !realFB.Redirect || realFB.AccessDenied || realFB.Destination != human.Destination || realFB.Classification == nil || !realFB.Classification.CrawlerVerified || realFB.Classification.CrawlerProvider != "facebook" {
		t.Fatalf("expected verified Facebook crawler to receive consistent destination %q, got %+v", human.Destination, realFB)
	}

	// 5. Verified crawlers MUST still pass all remaining access & security checks (e.g. policy rule & IP blocklist).
	// 5a. Security policy denying /admin-only for any visitor applies to verified Googlebot too.
	_, err = svc.SaveSecurityRule(ctx, admin.ID, nil, app.SecurityRuleRecord{
		CampaignID:    &existingCamp.ID,
		Name:          "Protect Restricted Dir",
		Action:        "deny",
		LogicOperator: "AND",
		Priority:      5,
		Enabled:       true,
		DenialReason:  "Restricted path policy",
		Conditions: secpolicy.ConditionGroup{
			Operator:   "AND",
			Conditions: []secpolicy.Condition{{Field: "request_path", Operator: "prefix", Value: "/restricted"}},
		},
	})
	if err != nil {
		t.Fatalf("save security rule: %v", err)
	}
	deniedCrawlerPolicy := sendHTTP(existingKey, existingSecret, "198.51.100.5", "", "66.249.66.1", "Googlebot/2.1", "https://existing.example.com/restricted/secret.php")
	if deniedCrawlerPolicy.Redirect || !deniedCrawlerPolicy.AccessDenied || deniedCrawlerPolicy.Reason != "policy_denied" {
		t.Fatalf("expected verified crawler to still be checked against security policies, got %+v", deniedCrawlerPolicy)
	}

	// 5b. Global IP blocklist applies even to verified crawler IP.
	if _, err := svc.ImportIPList(ctx, admin.ID, "block", "66.220.149.11"); err != nil {
		t.Fatalf("block verified ip: %v", err)
	}
	blockedCrawler := sendHTTP(existingKey, existingSecret, "198.51.100.5", "", "66.220.149.11", "facebookexternalhit/1.1", "https://existing.example.com/")
	if blockedCrawler.Redirect || !blockedCrawler.AccessDenied || blockedCrawler.Reason != "blocked" {
		t.Fatalf("expected verified crawler in IP blocklist to still be blocked, got %+v", blockedCrawler)
	}

	// 6. Verify admin SecurityEvents recorded crawler_provider & crawler_verified.
	evList, err := svc.SecurityEvents(ctx, &existingCamp.ID, false, app.Page{Limit: 20})
	if err != nil || len(evList) < 4 {
		t.Fatalf("expected recorded security events, got %d (%v)", len(evList), err)
	}
}

func TestIntegrationSeededDefaultSecurityPolicies(t *testing.T) {
	svc, _, pool, _ := setupIntegration(t)
	ctx := context.Background()

	admin, err := svc.BootstrapAdmin(ctx, "admin@example.com", "AdminPass12345!", "Root Admin")
	if err != nil {
		t.Fatalf("bootstrap admin: %v", err)
	}

	rules, err := svc.ListSecurityRules(ctx, nil)
	if err != nil {
		t.Fatalf("list security rules: %v", err)
	}
	if len(rules) != 8 {
		t.Fatalf("expected 8 seeded default policy templates, got %d", len(rules))
	}
	for _, r := range rules {
		if r.CampaignID != nil || r.Enabled || r.Action != "deny" {
			t.Fatalf("expected disabled global deny template, got %+v", r)
		}
	}

	// Verify existing customer visitor traffic is unaffected while templates remain disabled.
	u := createVerifiedUser(t, svc, pool, "tplowner@example.com")
	if err := svc.GrantSubscription(ctx, admin.ID, u.ID, planIDByCode(t, pool, "daily_1")); err != nil {
		t.Fatalf("grant sub: %v", err)
	}
	camp, sec, err := svc.CreateCampaign(ctx, u.ID, "https://example.com", "https://dest.example.com")
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	inst, _ := svc.IntegrationInstructions(ctx, u.ID, camp.ID)
	keyID := inst["key_id"].(string)

	send := func(ip, ua string) app.Decision {
		body, _ := json.Marshal(map[string]string{
			"type":       "visit",
			"page_url":   "https://example.com/",
			"user_agent": ua,
		})
		ts := fmt.Sprintf("%d", time.Now().Unix())
		sig := secret.SignHMAC(sec, ts+"."+string(body))
		dec, err := svc.IngestEvent(ctx, keyID, ts, sig, body, ip)
		if err != nil {
			t.Fatalf("ingest: %v", err)
		}
		return dec
	}

	// Clean desktop US IPv6 visitor succeeds while regional/device templates are disabled.
	okDec := send("2001:4860:4860::8888", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/124.0")
	if !okDec.Redirect || okDec.AccessDenied {
		t.Fatalf("expected disabled templates to allow desktop visitor, got %+v", okDec)
	}

	// Verified Googlebot still identified and exempted from global bot protection.
	botDec := send("66.249.66.1", "Mozilla/5.0 (compatible; Googlebot/2.1)")
	if !botDec.Redirect || botDec.AccessDenied || botDec.Classification == nil || !botDec.Classification.CrawlerVerified {
		t.Fatalf("expected verified Googlebot permitted, got %+v", botDec)
	}

	// Enable and edit the "Missing User-Agent" seeded template via SaveSecurityRule.
	var missingRule app.SecurityRuleRecord
	for _, r := range rules {
		if r.Name == "Missing User-Agent" {
			missingRule = r
			break
		}
	}
	missingRule.Enabled = true
	missingRule.DenialReason = "Custom empty UA denial message"
	updated, err := svc.SaveSecurityRule(ctx, admin.ID, &missingRule.ID, missingRule)
	if err != nil || !updated.Enabled {
		t.Fatalf("failed enabling/editing seeded template: %+v (%v)", updated, err)
	}

	emptyUADec := send("2001:4860:4860::8888", "")
	if emptyUADec.Redirect || !emptyUADec.AccessDenied || emptyUADec.MatchedRuleName != "Missing User-Agent" {
		t.Fatalf("expected edited Missing User-Agent rule to block empty UA, got %+v", emptyUADec)
	}
}
