package app

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"adtrafficmonitor/internal/money"
	"adtrafficmonitor/internal/netpolicy"
	"adtrafficmonitor/internal/payments"
)

type Page struct {
	Query  string
	Status string
	Limit  int
	Offset int
}

func normalizePage(page Page) Page {
	if page.Limit < 1 || page.Limit > 100 {
		page.Limit = 20
	}
	if page.Offset < 0 {
		page.Offset = 0
	}
	return page
}

// SearchUsers returns a page of accounts.
func (s *Service) SearchUsers(ctx context.Context, page Page) ([]User, int, error) {
	page = normalizePage(page)
	where := `WHERE ($1 = '' OR email ILIKE '%' || $1 || '%' OR display_name ILIKE '%' || $1 || '%') AND ($2 = '' OR status = $2 OR role = $2)`
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users `+where, page.Query, page.Status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+userSelect+` FROM users `+where+` ORDER BY created_at DESC LIMIT $3 OFFSET $4`, page.Query, page.Status, page.Limit, page.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}
	return users, total, rows.Err()
}

// GetUser returns an account for an administrator.
func (s *Service) GetUser(ctx context.Context, id uuid.UUID) (User, error) {
	user, err := scanUser(s.pool.QueryRow(ctx, `SELECT `+userSelect+` FROM users WHERE id = $1`, id))
	if err != nil {
		return User{}, fail(404, "not_found", "User not found")
	}
	return user, nil
}

// SetUserStatus suspends or reactivates an account and revokes sessions on suspension.
func (s *Service) SetUserStatus(ctx context.Context, actor, id uuid.UUID, status string) error {
	if status != "active" && status != "suspended" {
		return fail(422, "invalid_status", "Status must be active or suspended")
	}
	if actor == id && status == "suspended" {
		return fail(403, "forbidden", "You cannot suspend your own account")
	}
	tag, err := s.pool.Exec(ctx, `UPDATE users SET status = $2, updated_at = now() WHERE id = $1`, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fail(404, "not_found", "User not found")
	}
	if status == "suspended" {
		_, _ = s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, id)
	}
	return s.audit(ctx, s.pool, &actor, "user."+status, "user", id.String(), "", nil)
}

// RevokeSessions ends every session for an account.
func (s *Service) RevokeSessions(ctx context.Context, actor, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, id)
	if err != nil {
		return err
	}
	return s.audit(ctx, s.pool, &actor, "user.revoke_sessions", "user", id.String(), "", nil)
}

// AdminCampaigns searches every campaign.
func (s *Service) AdminCampaigns(ctx context.Context, page Page) ([]Campaign, int, error) {
	page = normalizePage(page)
	where := `WHERE c.status <> 'deleted' AND ($1 = '' OR c.name ILIKE '%' || $1 || '%' OR c.website_url ILIKE '%' || $1 || '%' OR u.email ILIKE '%' || $1 || '%') AND ($2 = '' OR c.status = $2)`
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM campaigns c JOIN users u ON u.id = c.user_id `+where, page.Query, page.Status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT c.id, c.user_id, c.public_id, c.name, c.website_url, c.destination_url, c.status, COALESCE(SUM(d.visits), 0), c.created_at, c.updated_at
		FROM campaigns c
		JOIN users u ON u.id = c.user_id
		LEFT JOIN campaign_daily_stats d ON d.campaign_id = c.id `+where+`
		GROUP BY c.id
		ORDER BY c.created_at DESC LIMIT $3 OFFSET $4`,
		page.Query, page.Status, page.Limit, page.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items, err := collectCampaigns(rows)
	return items, total, err
}

// AdminSetCampaign changes administrator control of a campaign.
func (s *Service) AdminSetCampaign(ctx context.Context, actor, id uuid.UUID, status string) error {
	suspended := status == "suspended"
	tag, err := s.pool.Exec(ctx, `
		UPDATE campaigns
		SET status = $2, suspended_by_admin = $3,
		    deleted_at = CASE WHEN $2 = 'deleted' THEN now() ELSE deleted_at END,
		    updated_at = now()
		WHERE id = $1`, id, status, suspended)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fail(404, "not_found", "Campaign not found")
	}
	return s.audit(ctx, s.pool, &actor, "admin.campaign."+status, "campaign", id.String(), "", nil)
}

type PlanInput struct {
	DisplayName   string
	Duration      string
	CampaignLimit *int32
	Price         string
	Enabled       bool
	DisplayOrder  int
}

// SavePlan creates or updates a plan. Existing invoices keep their snapshots.
func (s *Service) SavePlan(ctx context.Context, actor uuid.UUID, id *uuid.UUID, input PlanInput) (Plan, error) {
	seconds := map[string]int{"daily": 86400, "weekly": 604800, "monthly": 2592000}[input.Duration]
	if seconds == 0 {
		return Plan{}, fail(422, "invalid_duration", "Duration must be daily, weekly, or monthly")
	}
	price, err := money.Parse(input.Price)
	if err != nil || price <= 0 {
		return Plan{}, fail(422, "invalid_price", "Enter a USDT price greater than zero")
	}
	if input.CampaignLimit != nil && *input.CampaignLimit <= 0 {
		return Plan{}, fail(422, "invalid_limit", "Campaign limit must be positive or unlimited")
	}
	name := strings.TrimSpace(input.DisplayName)
	if name == "" || len(name) > 80 {
		return Plan{}, fail(422, "invalid_name", "Enter a plan name")
	}
	var plan Plan
	if id == nil {
		code := fmt.Sprintf("%s_%d_%d", input.Duration, time.Now().Unix(), input.DisplayOrder)
		plan, err = scanPlan(s.pool.QueryRow(ctx, `
			INSERT INTO plans (code, display_name, duration, duration_seconds, campaign_limit, price_micro, enabled, display_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, code, display_name, duration, duration_seconds, campaign_limit, price_micro, enabled, display_order, created_at, updated_at`,
			code, name, input.Duration, seconds, input.CampaignLimit, price, input.Enabled, input.DisplayOrder))
	} else {
		plan, err = scanPlan(s.pool.QueryRow(ctx, `
			UPDATE plans
			SET display_name = $2, duration = $3, duration_seconds = $4, campaign_limit = $5, price_micro = $6, enabled = $7, display_order = $8, updated_at = now()
			WHERE id = $1
			RETURNING id, code, display_name, duration, duration_seconds, campaign_limit, price_micro, enabled, display_order, created_at, updated_at`,
			*id, name, input.Duration, seconds, input.CampaignLimit, price, input.Enabled, input.DisplayOrder))
	}
	if err != nil {
		return Plan{}, err
	}
	_ = s.audit(ctx, s.pool, &actor, "plan.save", "plan", plan.ID.String(), "", nil)
	return plan, nil
}

// SetPlanEnabled toggles purchases without cancelling current subscriptions.
func (s *Service) SetPlanEnabled(ctx context.Context, actor, id uuid.UUID, enabled bool) error {
	tag, err := s.pool.Exec(ctx, `UPDATE plans SET enabled = $2, updated_at = now() WHERE id = $1`, id, enabled)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fail(404, "not_found", "Plan not found")
	}
	return s.audit(ctx, s.pool, &actor, "plan.enabled", "plan", id.String(), "", map[string]any{"enabled": enabled})
}

// AdminInvoices searches invoices.
func (s *Service) AdminInvoices(ctx context.Context, page Page) ([]Invoice, int, error) {
	page = normalizePage(page)
	where := `WHERE ($1 = '' OR id::text ILIKE '%' || $1 || '%' OR deposit_address ILIKE '%' || $1 || '%') AND ($2 = '' OR status = $2)`
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM payment_invoices `+where, page.Query, page.Status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, plan_id, status, amount_micro, received_micro, network, token_contract, deposit_address, expires_at, plan_snapshot, confirmed_at, created_at
		FROM payment_invoices `+where+` ORDER BY created_at DESC LIMIT $3 OFFSET $4`, page.Query, page.Status, page.Limit, page.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items, err := collectInvoices(rows)
	return items, total, err
}

// ReconcileInvoice activates a subscription from an already stored, matching transfer.
func (s *Service) ReconcileInvoice(ctx context.Context, actor, invoiceID, transactionID uuid.UUID) (Invoice, error) {
	err := s.tx(ctx, func(tx pgx.Tx) error {
		var invoice Invoice
		var raw []byte
		var userID uuid.UUID
		err := tx.QueryRow(ctx, `
			SELECT id, user_id, status, amount_micro, received_micro, network, token_contract, deposit_address, expires_at, plan_snapshot
			FROM payment_invoices WHERE id = $1 FOR UPDATE`, invoiceID).Scan(&invoice.ID, &userID, &invoice.Status, &invoice.AmountMicro, &invoice.ReceivedMicro, &invoice.Network, &invoice.TokenContract, &invoice.DepositAddress, &invoice.ExpiresAt, &raw)
		if err != nil {
			return fail(404, "not_found", "Invoice not found")
		}
		var txNetwork, contract, to string
		var amount int64
		var success, removed bool
		var conf int
		err = tx.QueryRow(ctx, `
			SELECT network, token_contract, to_address, amount_micro, success, removed, confirmations
			FROM blockchain_transactions WHERE id = $1 AND invoice_id = $2`, transactionID, invoiceID).
			Scan(&txNetwork, &contract, &to, &amount, &success, &removed, &conf)
		if err != nil || !success || removed || txNetwork != invoice.Network || contract != invoice.TokenContract || to != invoice.DepositAddress || conf < s.cfg.Confirmations {
			return fail(422, "unverified", "Only a stored, successful official-token transfer can be reconciled")
		}
		if invoice.ReceivedMicro < invoice.AmountMicro {
			return fail(422, "underpaid", "The verified amount does not cover this invoice")
		}
		status := "confirmed"
		if invoice.ReceivedMicro > invoice.AmountMicro {
			status = "overpaid"
		}
		if _, err := tx.Exec(ctx, `UPDATE payment_invoices SET status = $2, confirmed_at = COALESCE(confirmed_at, now()), updated_at = now() WHERE id = $1`, invoiceID, status); err != nil {
			return err
		}
		if invoice.Status == "confirmed" || invoice.Status == "overpaid" {
			return nil
		}
		return s.activateSnapshot(ctx, tx, userID, raw, "payment")
	})
	if err != nil {
		return Invoice{}, err
	}
	_ = s.audit(ctx, s.pool, &actor, "payment.reconcile", "invoice", invoiceID.String(), "", map[string]any{"transaction_id": transactionID.String()})
	return s.adminInvoice(ctx, invoiceID)
}

// ExportInvoices returns CSV for the current filter.
func (s *Service) ExportInvoices(ctx context.Context, page Page) ([]byte, error) {
	page.Limit = 100
	page.Offset = 0
	items, _, err := s.AdminInvoices(ctx, page)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	_ = writer.Write([]string{"id", "user_id", "status", "amount_usdt", "received_usdt", "network", "address", "created_at"})
	for _, item := range items {
		_ = writer.Write([]string{item.ID.String(), item.UserID.String(), item.Status, money.Format(item.AmountMicro), money.Format(item.ReceivedMicro), item.Network, item.DepositAddress, item.CreatedAt.Format(time.RFC3339)})
	}
	writer.Flush()
	return buf.Bytes(), writer.Error()
}

// ImportAddresses stores watch-only deposit addresses. Private keys are never accepted.
func (s *Service) ImportAddresses(ctx context.Context, actor uuid.UUID, addresses []string) (int, error) {
	inserted := 0
	for _, address := range addresses {
		address = strings.TrimSpace(address)
		if !payments.ValidateTronAddress(address) {
			continue
		}
		var index int
		_ = s.pool.QueryRow(ctx, `SELECT COALESCE(MAX(derivation_index), -1) + 1 FROM wallet_addresses WHERE network = $1`, s.cfg.PaymentNetwork).Scan(&index)
		tag, err := s.pool.Exec(ctx, `
			INSERT INTO wallet_addresses (network, address, derivation_index, status)
			VALUES ($1, $2, $3, 'available') ON CONFLICT (address) DO NOTHING`, s.cfg.PaymentNetwork, address, index)
		if err != nil {
			return inserted, err
		}
		inserted += int(tag.RowsAffected())
	}
	var actorPtr *uuid.UUID
	if actor != uuid.Nil {
		actorPtr = &actor
	}
	_ = s.audit(ctx, s.pool, actorPtr, "wallet.import", "wallet", s.cfg.PaymentNetwork, "", map[string]any{"inserted": inserted})
	return inserted, nil
}

// WalletAddresses lists deposit addresses without any key material.
func (s *Service) WalletAddresses(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.pool.Query(ctx, `SELECT address, status, derivation_index, created_at FROM wallet_addresses WHERE network = $1 ORDER BY derivation_index DESC LIMIT 200`, s.cfg.PaymentNetwork)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var address, status string
		var index int
		var created time.Time
		if err := rows.Scan(&address, &status, &index, &created); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{"address": address, "status": status, "derivation_index": index, "created_at": created})
	}
	return items, rows.Err()
}

// WalletCounts returns address counts grouped by status for the active payment network.
func (s *Service) WalletCounts(ctx context.Context) map[string]int {
	counts := map[string]int{"available": 0, "assigned": 0, "retired": 0}
	rows, err := s.pool.Query(ctx, `SELECT status, count(*) FROM wallet_addresses WHERE network = $1 GROUP BY status`, s.cfg.PaymentNetwork)
	if err != nil {
		return counts
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var n int
		if rows.Scan(&status, &n) == nil {
			counts[status] = n
		}
	}
	return counts
}

func ipListTable(listType string) (string, error) {
	switch listType {
	case "block":
		return "ip_blocklist", nil
	case "allow":
		return "ip_allowlist", nil
	case "proxy":
		return "ip_proxy_ranges", nil
	default:
		return "", fail(422, "invalid_list", "List must be block, allow, or proxy")
	}
}

// ImportIPList validates and inserts block, allow, or proxy CIDR entries.
func (s *Service) ImportIPList(ctx context.Context, actor uuid.UUID, listType, raw string) (map[string]int, error) {
	table, err := ipListTable(listType)
	if err != nil {
		return nil, err
	}
	inserted, duplicates, invalid := 0, 0, 0
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		prefix, err := netpolicy.ParseListEntry(line)
		if err != nil {
			invalid++
			continue
		}
		tag, err := s.pool.Exec(ctx, fmt.Sprintf(`INSERT INTO %s (cidr, created_by) VALUES ($1::cidr, $2) ON CONFLICT (cidr) DO NOTHING`, table), prefix.String(), actor)
		if err != nil {
			invalid++
			continue
		}
		if tag.RowsAffected() == 0 {
			duplicates++
		} else {
			inserted++
		}
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO list_imports (list_type, actor_id, inserted_count, duplicate_count, invalid_count)
		VALUES ($1, $2, $3, $4, $5)`, listType, actor, inserted, duplicates, invalid)
	_ = s.audit(ctx, s.pool, &actor, "abuse.import", "ip_list", listType, "", map[string]any{"inserted": inserted, "duplicates": duplicates, "invalid": invalid})
	return map[string]int{"inserted": inserted, "duplicates": duplicates, "invalid": invalid}, nil
}

// IPList returns one address list.
func (s *Service) IPList(ctx context.Context, listType string) ([]map[string]any, error) {
	table, err := ipListTable(listType)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT id, cidr::text, note, created_at FROM %s ORDER BY created_at DESC LIMIT 500`, table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id uuid.UUID
		var cidr, note string
		var created time.Time
		if err := rows.Scan(&id, &cidr, &note, &created); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{"id": id, "cidr": cidr, "note": note, "created_at": created})
	}
	return items, rows.Err()
}

// IPImportHistory returns recent bulk IP import records.
func (s *Service) IPImportHistory(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, list_type, actor_id, inserted_count, duplicate_count, invalid_count, created_at
		FROM list_imports ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id uuid.UUID
		var actor *uuid.UUID
		var listType string
		var inserted, dupes, invalid int
		var created time.Time
		if err := rows.Scan(&id, &listType, &actor, &inserted, &dupes, &invalid, &created); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{
			"id": id, "list_type": listType, "actor_id": actor,
			"inserted": inserted, "duplicates": dupes, "invalid": invalid, "created_at": created,
		})
	}
	return items, rows.Err()
}

// DeleteIP removes one list entry.
func (s *Service) DeleteIP(ctx context.Context, actor, id uuid.UUID, listType string) error {
	table, err := ipListTable(listType)
	if err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, table), id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fail(404, "not_found", "Entry not found")
	}
	return s.audit(ctx, s.pool, &actor, "abuse.delete", "ip_list", id.String(), "", nil)
}

var settingKeys = map[string]bool{
	"app_name": true, "maintenance_mode": true, "retention_days": true, "invoice_ttl_minutes": true,
	"login_rate_limit": true, "integration_rate_limit": true, "support_email": true, "bot_protection_enabled": true,
}

// Settings returns the editable application settings.
func (s *Service) Settings(ctx context.Context) (map[string]any, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, value FROM settings ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]any{}
	for rows.Next() {
		var key string
		var raw []byte
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		var value any
		if json.Unmarshal(raw, &value) == nil {
			out[key] = value
		}
	}
	out["payment_provider"] = providerLabel(s.cfg)
	out["wallet_provider"] = s.cfg.WalletProvider
	out["treasury_configured"] = s.cfg.TreasuryAddress != ""
	out["sweep_enabled"] = false
	return out, rows.Err()
}

// UpdateSettings writes whitelisted keys.
func (s *Service) UpdateSettings(ctx context.Context, actor uuid.UUID, values map[string]any) error {
	for key, value := range values {
		if !settingKeys[key] {
			return fail(422, "invalid_setting", "That setting cannot be changed")
		}
		raw, err := json.Marshal(value)
		if err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO settings (key, value, updated_at) VALUES ($1, $2, now())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, key, raw); err != nil {
			return err
		}
	}
	return s.audit(ctx, s.pool, &actor, "settings.update", "settings", "", "", nil)
}

// Announcement is a published notice.
type Announcement struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Audience  string    `json:"audience"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
}

// ListAnnouncements returns notices. Customers only receive published entries.
func (s *Service) ListAnnouncements(ctx context.Context, all bool) ([]Announcement, error) {
	query := `SELECT id, title, body, audience, published, created_at FROM announcements`
	if !all {
		query += ` WHERE published = true AND audience IN ('all', 'customers')`
	}
	query += ` ORDER BY created_at DESC LIMIT 50`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Announcement{}
	for rows.Next() {
		var item Announcement
		if err := rows.Scan(&item.ID, &item.Title, &item.Body, &item.Audience, &item.Published, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// SaveAnnouncement creates or updates a notice.
func (s *Service) SaveAnnouncement(ctx context.Context, actor uuid.UUID, id *uuid.UUID, title, body, audience string, published bool) (Announcement, error) {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if title == "" || body == "" {
		return Announcement{}, fail(422, "invalid_announcement", "Title and message are required")
	}
	if audience != "all" && audience != "customers" && audience != "administrators" {
		return Announcement{}, fail(422, "invalid_audience", "Audience is not supported")
	}
	var item Announcement
	var err error
	if id == nil {
		err = s.pool.QueryRow(ctx, `
			INSERT INTO announcements (title, body, audience, published) VALUES ($1, $2, $3, $4)
			RETURNING id, title, body, audience, published, created_at`, title, body, audience, published).
			Scan(&item.ID, &item.Title, &item.Body, &item.Audience, &item.Published, &item.CreatedAt)
	} else {
		err = s.pool.QueryRow(ctx, `
			UPDATE announcements SET title = $2, body = $3, audience = $4, published = $5, updated_at = now()
			WHERE id = $1 RETURNING id, title, body, audience, published, created_at`, *id, title, body, audience, published).
			Scan(&item.ID, &item.Title, &item.Body, &item.Audience, &item.Published, &item.CreatedAt)
	}
	if err != nil {
		return Announcement{}, err
	}
	_ = s.audit(ctx, s.pool, &actor, "announcement.save", "announcement", item.ID.String(), "", nil)
	return item, nil
}

// AuditLog returns recent administrative and security events.
func (s *Service) AuditLog(ctx context.Context, page Page) ([]map[string]any, error) {
	page = normalizePage(page)
	rows, err := s.pool.Query(ctx, `
		SELECT id, actor_id, action, target_type, target_id, metadata, created_at
		FROM audit_logs ORDER BY created_at DESC LIMIT $1 OFFSET $2`, page.Limit, page.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id int64
		var actor *uuid.UUID
		var action, targetType, targetID string
		var meta []byte
		var created time.Time
		if err := rows.Scan(&id, &actor, &action, &targetType, &targetID, &meta, &created); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{"id": id, "actor_id": actor, "action": action, "target_type": targetType, "target_id": targetID, "metadata": json.RawMessage(meta), "created_at": created})
	}
	return items, rows.Err()
}

// AdminOverview returns operational counts.
func (s *Service) AdminOverview(ctx context.Context) (map[string]any, error) {
	var users, subscribers, campaigns, pending int
	var revenue int64
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&users)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM subscriptions WHERE status = 'active' AND expires_at > now()`).Scan(&subscribers)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM campaigns WHERE status <> 'deleted'`).Scan(&campaigns)
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(SUM(amount_micro),0) FROM payment_invoices WHERE status IN ('confirmed', 'overpaid')`).Scan(&revenue)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM payment_invoices WHERE status IN ('pending', 'detected', 'confirming', 'manual_review')`).Scan(&pending)
	rows, _ := s.pool.Query(ctx, `SELECT status, count(*) FROM subscriptions GROUP BY status`)
	distribution := map[string]int{}
	if rows != nil {
		for rows.Next() {
			var status string
			var count int
			_ = rows.Scan(&status, &count)
			distribution[status] = count
		}
		rows.Close()
	}
	recent, _, _ := s.AdminInvoices(ctx, Page{Limit: 6})
	health, _ := s.SystemHealth(ctx)
	return map[string]any{
		"users": users, "active_subscribers": subscribers, "campaigns": campaigns,
		"confirmed_revenue_micro": revenue, "confirmed_revenue": money.Format(revenue),
		"pending_payments": pending, "subscription_distribution": distribution,
		"recent_invoices": recent, "health": health,
	}, nil
}

// SystemHealth reports dependencies and the worker heartbeat.
func (s *Service) SystemHealth(ctx context.Context) (map[string]any, error) {
	dbOK := s.pool.Ping(ctx) == nil
	redisOK := s.redis.Ping(ctx).Err() == nil
	var heartbeat string
	_ = s.pool.QueryRow(ctx, `SELECT value::text FROM settings WHERE key = 'worker_heartbeat'`).Scan(&heartbeat)
	jobs := []map[string]any{}
	rows, err := s.pool.Query(ctx, `SELECT name, last_started_at, last_finished_at, last_success_at, last_error FROM background_jobs ORDER BY name`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var name, lastError string
			var started, finished, success *time.Time
			_ = rows.Scan(&name, &started, &finished, &success, &lastError)
			jobs = append(jobs, map[string]any{"name": name, "last_started_at": started, "last_finished_at": finished, "last_success_at": success, "last_error": lastError})
		}
	}
	return map[string]any{"database": dbOK, "redis": redisOK, "worker_heartbeat": heartbeat, "jobs": jobs, "sweep_enabled": false}, nil
}

// MarkJob records a worker pass.
func (s *Service) MarkJob(ctx context.Context, name string, started time.Time, jobErr error) {
	message := ""
	success := any(time.Now().UTC())
	if jobErr != nil {
		message = trim(jobErr.Error(), 400)
		success = nil
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO background_jobs (name, last_started_at, last_finished_at, last_success_at, last_error)
		VALUES ($1, $2, now(), $3, $4)
		ON CONFLICT (name) DO UPDATE
		SET last_started_at = EXCLUDED.last_started_at, last_finished_at = now(),
		    last_success_at = COALESCE(EXCLUDED.last_success_at, background_jobs.last_success_at),
		    last_error = EXCLUDED.last_error`, name, started, success, message)
}
