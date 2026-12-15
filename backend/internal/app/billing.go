package app

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"adtrafficmonitor/internal/billing"
	"adtrafficmonitor/internal/money"
	"adtrafficmonitor/internal/payments"
	"adtrafficmonitor/internal/secret"
)

type planSnapshot struct {
	PlanID          string `json:"plan_id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	Duration        string `json:"duration"`
	DurationSeconds int    `json:"duration_seconds"`
	CampaignLimit   *int32 `json:"campaign_limit"`
	PriceMicro      int64  `json:"price_micro"`
}

// ListPlans returns enabled plans, or every plan for an administrator.
func (s *Service) ListPlans(ctx context.Context, includeDisabled bool) ([]Plan, error) {
	query := `SELECT id, code, display_name, duration, duration_seconds, campaign_limit, price_micro, enabled, display_order, created_at, updated_at FROM plans`
	if !includeDisabled {
		query += ` WHERE enabled = true`
	}
	query += ` ORDER BY display_order, display_name`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	plans := []Plan{}
	for rows.Next() {
		plan, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, rows.Err()
}

func scanPlan(row pgx.Row) (Plan, error) {
	var plan Plan
	err := row.Scan(&plan.ID, &plan.Code, &plan.DisplayName, &plan.Duration, &plan.DurationSeconds, &plan.CampaignLimit, &plan.PriceMicro, &plan.Enabled, &plan.DisplayOrder, &plan.CreatedAt, &plan.UpdatedAt)
	return plan, err
}

// CurrentSubscription returns the newest relevant subscription.
func (s *Service) CurrentSubscription(ctx context.Context, userID uuid.UUID) (*Subscription, error) {
	row := s.pool.QueryRow(ctx, subscriptionSelect+`
		WHERE user_id = $1
		ORDER BY CASE status WHEN 'active' THEN 0 WHEN 'suspended' THEN 1 ELSE 2 END, created_at DESC
		LIMIT 1`, userID)
	sub, err := scanSubscription(row)
	if err != nil {
		return nil, nil
	}
	return &sub, nil
}

// SubscriptionHistory lists subscription rows for one customer.
func (s *Service) SubscriptionHistory(ctx context.Context, userID uuid.UUID) ([]Subscription, error) {
	rows, err := s.pool.Query(ctx, subscriptionSelect+` WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Subscription{}
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, sub)
	}
	return items, rows.Err()
}

const subscriptionSelect = `
	SELECT id, plan_id, status, campaign_limit, duration_seconds, price_micro, plan_name, starts_at, expires_at,
	       COALESCE(pending_plan_name, ''), pending_campaign_limit, pending_duration_seconds, pending_starts_at, source, created_at
	FROM subscriptions `

func scanSubscription(row pgx.Row) (Subscription, error) {
	var sub Subscription
	err := row.Scan(&sub.ID, &sub.PlanID, &sub.Status, &sub.CampaignLimit, &sub.DurationSeconds, &sub.PriceMicro, &sub.PlanName, &sub.StartsAt, &sub.ExpiresAt, &sub.PendingPlanName, &sub.PendingCampaignLimit, &sub.PendingDurationSeconds, &sub.PendingStartsAt, &sub.Source, &sub.CreatedAt)
	return sub, err
}

// Checkout creates or reuses an invoice for an enabled plan.
func (s *Service) Checkout(ctx context.Context, userID, planID uuid.UUID) (Invoice, error) {
	var invoice Invoice
	err := s.tx(ctx, func(tx pgx.Tx) error {
		var userStatus string
		var verified *time.Time
		if err := tx.QueryRow(ctx, `SELECT status, email_verified_at FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&userStatus, &verified); err != nil {
			return err
		}
		if userStatus != "active" || verified == nil {
			return fail(403, "account", "Verify your account before purchasing")
		}
		var suspended bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscriptions WHERE user_id = $1 AND status = 'suspended')`, userID).Scan(&suspended)
		if suspended {
			return fail(403, "subscription_suspended", "Contact support to change a suspended subscription")
		}
		plan, err := scanPlan(tx.QueryRow(ctx, `SELECT id, code, display_name, duration, duration_seconds, campaign_limit, price_micro, enabled, display_order, created_at, updated_at FROM plans WHERE id = $1`, planID))
		if err != nil || !plan.Enabled || plan.PriceMicro <= 0 {
			return fail(404, "plan_unavailable", "This plan is not available")
		}
		err = tx.QueryRow(ctx, `
			SELECT id, user_id, plan_id, status, amount_micro, received_micro, network, token_contract, deposit_address, expires_at, plan_snapshot, confirmed_at, created_at
			FROM payment_invoices
			WHERE user_id = $1 AND plan_id = $2 AND status IN ('pending', 'detected', 'confirming', 'underpaid') AND expires_at > now()
			ORDER BY created_at DESC LIMIT 1`, userID, planID).Scan(
			&invoice.ID, &invoice.UserID, &invoice.PlanID, &invoice.Status, &invoice.AmountMicro, &invoice.ReceivedMicro, &invoice.Network, &invoice.TokenContract, &invoice.DepositAddress, &invoice.ExpiresAt, &invoice.PlanSnapshot, &invoice.ConfirmedAt, &invoice.CreatedAt)
		if err == nil {
			return nil
		}
		address, err := s.allocateAddress(ctx, tx)
		if err != nil {
			return err
		}
		snap := planSnapshot{PlanID: plan.ID.String(), Code: plan.Code, Name: plan.DisplayName, Duration: plan.Duration, DurationSeconds: plan.DurationSeconds, CampaignLimit: plan.CampaignLimit, PriceMicro: plan.PriceMicro}
		raw, _ := json.Marshal(snap)
		ttl := s.settingInt(ctx, "invoice_ttl_minutes", 60)
		if ttl < 10 {
			ttl = 10
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO payment_invoices (user_id, plan_id, status, amount_micro, network, token_contract, deposit_address, expires_at, plan_snapshot)
			VALUES ($1, $2, 'pending', $3, $4, $5, $6, now() + make_interval(mins => $7), $8)
			RETURNING id, user_id, plan_id, status, amount_micro, received_micro, network, token_contract, deposit_address, expires_at, plan_snapshot, confirmed_at, created_at`,
			userID, plan.ID, plan.PriceMicro, s.cfg.PaymentNetwork, s.cfg.USDTContract, address, ttl, raw).Scan(
			&invoice.ID, &invoice.UserID, &invoice.PlanID, &invoice.Status, &invoice.AmountMicro, &invoice.ReceivedMicro, &invoice.Network, &invoice.TokenContract, &invoice.DepositAddress, &invoice.ExpiresAt, &invoice.PlanSnapshot, &invoice.ConfirmedAt, &invoice.CreatedAt)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE wallet_addresses SET status = 'assigned', assigned_invoice_id = $2 WHERE address = $1`, address, invoice.ID)
		return err
	})
	if err != nil {
		return Invoice{}, err
	}
	_ = s.audit(ctx, s.pool, &userID, "payment.checkout", "invoice", invoice.ID.String(), "", nil)
	return invoice, nil
}

func (s *Service) allocateAddress(ctx context.Context, tx pgx.Tx) (string, error) {
	if s.cfg.WalletProvider == "mock" && !s.cfg.Production() {
		var index int
		if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(derivation_index), -1) + 1 FROM wallet_addresses WHERE network = $1`, s.cfg.PaymentNetwork).Scan(&index); err != nil {
			return "", err
		}
		address := secret.MockAddress(index, s.cfg.EncryptionKey)
		_, err := tx.Exec(ctx, `
			INSERT INTO wallet_addresses (network, address, derivation_index, status)
			VALUES ($1, $2, $3, 'available')`, s.cfg.PaymentNetwork, address, index)
		return address, err
	}
	var address string
	err := tx.QueryRow(ctx, `
		UPDATE wallet_addresses SET status = 'assigned'
		WHERE id = (
			SELECT id FROM wallet_addresses
			WHERE network = $1 AND status = 'available'
			ORDER BY derivation_index
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING address`, s.cfg.PaymentNetwork).Scan(&address)
	if err != nil {
		return "", fail(503, "no_deposit_address", "No deposit address is available. An administrator must import watch-only addresses.")
	}
	return address, nil
}

// ListInvoices returns a customer's invoices.
func (s *Service) ListInvoices(ctx context.Context, userID uuid.UUID) ([]Invoice, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, plan_id, status, amount_micro, received_micro, network, token_contract, deposit_address, expires_at, plan_snapshot, confirmed_at, created_at
		FROM payment_invoices WHERE user_id = $1 ORDER BY created_at DESC LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectInvoices(rows)
}

// GetInvoice returns one owned invoice and its transactions.
func (s *Service) GetInvoice(ctx context.Context, userID, id uuid.UUID) (Invoice, error) {
	var invoice Invoice
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, plan_id, status, amount_micro, received_micro, network, token_contract, deposit_address, expires_at, plan_snapshot, confirmed_at, created_at
		FROM payment_invoices WHERE id = $1 AND user_id = $2`, id, userID).Scan(
		&invoice.ID, &invoice.UserID, &invoice.PlanID, &invoice.Status, &invoice.AmountMicro, &invoice.ReceivedMicro, &invoice.Network, &invoice.TokenContract, &invoice.DepositAddress, &invoice.ExpiresAt, &invoice.PlanSnapshot, &invoice.ConfirmedAt, &invoice.CreatedAt)
	if err != nil {
		return Invoice{}, fail(404, "not_found", "Invoice not found")
	}
	invoice.Transactions, err = s.invoiceTransactions(ctx, invoice.ID)
	return invoice, err
}

func (s *Service) invoiceTransactions(ctx context.Context, invoiceID uuid.UUID) ([]ChainTx, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, tx_id, amount_micro, confirmations, success, removed, block_time
		FROM blockchain_transactions WHERE invoice_id = $1 ORDER BY block_time`, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ChainTx{}
	for rows.Next() {
		var tx ChainTx
		if err := rows.Scan(&tx.ID, &tx.TxID, &tx.AmountMicro, &tx.Confirmations, &tx.Success, &tx.Removed, &tx.BlockTime); err != nil {
			return nil, err
		}
		items = append(items, tx)
	}
	return items, rows.Err()
}

func collectInvoices(rows pgx.Rows) ([]Invoice, error) {
	items := []Invoice{}
	for rows.Next() {
		var invoice Invoice
		if err := rows.Scan(&invoice.ID, &invoice.UserID, &invoice.PlanID, &invoice.Status, &invoice.AmountMicro, &invoice.ReceivedMicro, &invoice.Network, &invoice.TokenContract, &invoice.DepositAddress, &invoice.ExpiresAt, &invoice.PlanSnapshot, &invoice.ConfirmedAt, &invoice.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, invoice)
	}
	return items, rows.Err()
}

// SimulatePayment inserts a deterministic mock transfer and reconciles it.
func (s *Service) SimulatePayment(ctx context.Context, actor, invoiceID uuid.UUID, outcome string) (Invoice, error) {
	if s.cfg.Production() || s.cfg.PaymentProvider != "mock" {
		return Invoice{}, fail(403, "simulation_disabled", "Payment simulation is available only for the development mock provider")
	}
	var address, contract, network, status string
	var amount int64
	var expires time.Time
	err := s.pool.QueryRow(ctx, `SELECT deposit_address, token_contract, network, amount_micro, expires_at, status FROM payment_invoices WHERE id = $1`, invoiceID).
		Scan(&address, &contract, &network, &amount, &expires, &status)
	if err != nil {
		return Invoice{}, fail(404, "not_found", "Invoice not found")
	}
	transfer := payments.Transfer{Network: network, TxID: "sim_" + uuid.NewString(), Contract: contract, To: address, AmountMicro: amount, Success: true, Confirmations: s.cfg.Confirmations, BlockTime: time.Now().UTC()}
	switch outcome {
	case "exact", "":
	case "underpaid":
		transfer.AmountMicro = amount / 2
		if transfer.AmountMicro < 1 {
			transfer.AmountMicro = 1
		}
	case "overpaid":
		transfer.AmountMicro = amount + 1
	case "late":
		transfer.BlockTime = expires.Add(time.Minute)
	case "failed":
		transfer.Success = false
	case "fake_token":
		transfer.Contract = "TFakeTokenContract000000000000000"
	case "confirming":
		transfer.Confirmations = 1
	default:
		return Invoice{}, fail(422, "invalid_outcome", "Unknown simulation outcome")
	}
	if err := s.insertMock(ctx, transfer); err != nil {
		return Invoice{}, err
	}
	if err := s.ScanMock(ctx); err != nil {
		return Invoice{}, err
	}
	_ = s.audit(ctx, s.pool, &actor, "payment.simulate", "invoice", invoiceID.String(), "", map[string]any{"outcome": outcome})
	return s.adminInvoice(ctx, invoiceID)
}

func (s *Service) insertMock(ctx context.Context, transfer payments.Transfer) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO mock_chain_transfers (network, tx_id, event_index, token_contract, to_address, amount_micro, success, confirmations, block_number, block_time, removed)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		transfer.Network, transfer.TxID, transfer.EventIndex, transfer.Contract, transfer.To, transfer.AmountMicro, transfer.Success, transfer.Confirmations, transfer.BlockNumber, transfer.BlockTime, transfer.Removed)
	return err
}

// ScanMock reads the deterministic chain and applies new transfers.
func (s *Service) ScanMock(ctx context.Context) error {
	var checkpoint string
	_ = s.pool.QueryRow(ctx, `SELECT checkpoint FROM blockchain_scan_checkpoints WHERE network = $1`, "mock:"+s.cfg.PaymentNetwork).Scan(&checkpoint)
	var start int64
	fmt.Sscan(checkpoint, &start)
	if start > 20 {
		start -= 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, network, tx_id, event_index, token_contract, to_address, amount_micro, success, confirmations, block_number, block_time, removed
		FROM mock_chain_transfers WHERE id > $1 ORDER BY id`, start)
	if err != nil {
		return err
	}
	defer rows.Close()
	var last int64
	var batch []payments.Transfer
	var ids []int64
	for rows.Next() {
		var id int64
		var transfer payments.Transfer
		if err := rows.Scan(&id, &transfer.Network, &transfer.TxID, &transfer.EventIndex, &transfer.Contract, &transfer.To, &transfer.AmountMicro, &transfer.Success, &transfer.Confirmations, &transfer.BlockNumber, &transfer.BlockTime, &transfer.Removed); err != nil {
			return err
		}
		batch = append(batch, transfer)
		ids = append(ids, id)
		last = id
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, transfer := range batch {
		if err := s.ApplyTransfer(ctx, transfer); err != nil {
			return err
		}
	}
	if last > 0 {
		_, err = s.pool.Exec(ctx, `
			INSERT INTO blockchain_scan_checkpoints (network, checkpoint, updated_at)
			VALUES ($1, $2, now())
			ON CONFLICT (network) DO UPDATE SET checkpoint = EXCLUDED.checkpoint, updated_at = now()`,
			"mock:"+s.cfg.PaymentNetwork, fmt.Sprintf("%d", last))
	}
	return err
}

// ApplyTransfer records one normalized transfer and recomputes the invoice.
func (s *Service) ApplyTransfer(ctx context.Context, transfer payments.Transfer) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		var txRowID uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO blockchain_transactions (network, tx_id, event_index, token_contract, to_address, amount_micro, success, confirmations, block_number, block_time, removed)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			ON CONFLICT (network, tx_id, event_index) DO UPDATE
			SET confirmations = GREATEST(blockchain_transactions.confirmations, EXCLUDED.confirmations),
			    removed = EXCLUDED.removed, success = EXCLUDED.success
			RETURNING id`,
			transfer.Network, transfer.TxID, transfer.EventIndex, transfer.Contract, transfer.To, transfer.AmountMicro, transfer.Success, transfer.Confirmations, transfer.BlockNumber, transfer.BlockTime, transfer.Removed).Scan(&txRowID)
		if err != nil {
			return err
		}
		var invoiceID uuid.UUID
		var userID uuid.UUID
		err = tx.QueryRow(ctx, `
			SELECT id, user_id FROM payment_invoices
			WHERE network = $1 AND deposit_address = $2 AND status <> 'cancelled'
			ORDER BY created_at DESC LIMIT 1`, transfer.Network, transfer.To).Scan(&invoiceID, &userID)
		if err != nil {
			return nil
		}
		_, _ = tx.Exec(ctx, `UPDATE blockchain_transactions SET invoice_id = $2 WHERE id = $1 AND invoice_id IS NULL`, txRowID, invoiceID)
		return s.recomputeInvoice(ctx, tx, invoiceID, userID)
	})
}

func (s *Service) recomputeInvoice(ctx context.Context, tx pgx.Tx, invoiceID, userID uuid.UUID) error {
	var invoice Invoice
	var snapshotRaw []byte
	err := tx.QueryRow(ctx, `
		SELECT id, status, amount_micro, network, token_contract, deposit_address, expires_at, plan_snapshot
		FROM payment_invoices WHERE id = $1 FOR UPDATE`, invoiceID).Scan(&invoice.ID, &invoice.Status, &invoice.AmountMicro, &invoice.Network, &invoice.TokenContract, &invoice.DepositAddress, &invoice.ExpiresAt, &snapshotRaw)
	if err != nil {
		return err
	}
	if invoice.Status == "confirmed" || invoice.Status == "overpaid" || invoice.Status == "cancelled" {
		return nil
	}
	_, _ = tx.Exec(ctx, `DELETE FROM payment_allocations WHERE invoice_id = $1`, invoiceID)
	rows, err := tx.Query(ctx, `
		SELECT id, amount_micro, confirmations, success, removed, block_time, token_contract, to_address, network
		FROM blockchain_transactions WHERE invoice_id = $1`, invoiceID)
	if err != nil {
		return err
	}
	type txRow struct {
		id        uuid.UUID
		amount    int64
		conf      int
		success   bool
		removed   bool
		blockTime time.Time
		contract  string
		to        string
		network   string
	}
	var txs []txRow
	for rows.Next() {
		var r txRow
		if err := rows.Scan(&r.id, &r.amount, &r.conf, &r.success, &r.removed, &r.blockTime, &r.contract, &r.to, &r.network); err != nil {
			rows.Close()
			return err
		}
		txs = append(txs, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	var onTime int64
	var late int64
	var pending int64
	for _, r := range txs {
		result := payments.Evaluate(payments.Invoice{
			Network: invoice.Network, Contract: invoice.TokenContract, Address: invoice.DepositAddress,
			AmountMicro: invoice.AmountMicro, ReceivedMicro: onTime, ExpiresAt: invoice.ExpiresAt, RequiredConf: s.cfg.Confirmations,
		}, payments.Transfer{Network: r.network, Contract: r.contract, To: r.to, AmountMicro: r.amount, Success: r.success, Confirmations: r.conf, BlockTime: r.blockTime, Removed: r.removed}, time.Now().UTC())
		if !result.Credit {
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO payment_allocations (invoice_id, transaction_id, amount_micro) VALUES ($1, $2, $3)`, invoiceID, r.id, r.amount); err != nil {
			return err
		}
		if r.blockTime.After(invoice.ExpiresAt) {
			late += r.amount
		} else if r.conf < s.cfg.Confirmations {
			pending += r.amount
		} else {
			onTime += r.amount
		}
	}
	status := "pending"
	activate := false
	switch {
	case onTime > invoice.AmountMicro:
		status = "overpaid"
		activate = true
	case onTime == invoice.AmountMicro && invoice.AmountMicro > 0:
		status = "confirmed"
		activate = true
	case late > 0 && onTime < invoice.AmountMicro:
		status = "manual_review"
	case onTime > 0:
		status = "underpaid"
	case pending > 0:
		status = "confirming"
	default:
		if time.Now().After(invoice.ExpiresAt) {
			next, _ := payments.ExpireStatus("pending", 0, invoice.AmountMicro, invoice.ExpiresAt, time.Now())
			status = next
		}
	}
	received := onTime + late + pending
	_, err = tx.Exec(ctx, `
		UPDATE payment_invoices
		SET status = $2, received_micro = $3, confirmed_at = CASE WHEN $4 THEN now() ELSE confirmed_at END, updated_at = now()
		WHERE id = $1`, invoiceID, status, received, activate)
	if err != nil || !activate {
		return err
	}
	return s.activateSnapshot(ctx, tx, userID, snapshotRaw, "payment")
}

func (s *Service) activateSnapshot(ctx context.Context, tx pgx.Tx, userID uuid.UUID, raw []byte, source string) error {
	var snap planSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return err
	}
	planID, err := uuid.Parse(snap.PlanID)
	if err != nil {
		return err
	}
	var existingID *uuid.UUID
	var existingStatus string
	var existingExpires *time.Time
	var existingLimit *int32
	err = tx.QueryRow(ctx, `
		SELECT id, status, expires_at, campaign_limit FROM subscriptions
		WHERE user_id = $1 AND status IN ('active', 'suspended')
		ORDER BY created_at DESC LIMIT 1 FOR UPDATE`, userID).Scan(&existingID, &existingStatus, &existingExpires, &existingLimit)
	now := time.Now().UTC()
	duration := time.Duration(snap.DurationSeconds) * time.Second
	nextLimit := snap.CampaignLimit
	if err != nil {
		_, err = tx.Exec(ctx, `
			INSERT INTO subscriptions (user_id, plan_id, status, campaign_limit, duration_seconds, price_micro, plan_name, starts_at, expires_at, source)
			VALUES ($1, $2, 'active', $3, $4, $5, $6, $7, $8, $9)`,
			userID, planID, nextLimit, snap.DurationSeconds, snap.PriceMicro, snap.Name, now, now.Add(duration), source)
		if err != nil {
			return err
		}
		return s.restoreCampaigns(ctx, tx, userID, nextLimit)
	}
	if existingStatus == "suspended" {
		base := now
		if existingExpires != nil && existingExpires.After(now) {
			base = *existingExpires
		}
		_, err = tx.Exec(ctx, `
			UPDATE subscriptions
			SET plan_id = $2, campaign_limit = $3, duration_seconds = $4, price_micro = $5, plan_name = $6,
			    expires_at = $7, source = $8, updated_at = now()
			WHERE id = $1`, *existingID, planID, nextLimit, snap.DurationSeconds, snap.PriceMicro, snap.Name, base.Add(duration), source)
		return err
	}
	current := limitValue(existingLimit)
	incoming := limitValue(nextLimit)
	expires := now
	if existingExpires != nil {
		expires = *existingExpires
	}
	switch billing.Compare(current, incoming) {
	case -1:
		_, err = tx.Exec(ctx, `
			UPDATE subscriptions
			SET pending_plan_id = $2, pending_plan_name = $3, pending_campaign_limit = $4,
			    pending_duration_seconds = $5, pending_price_micro = $6, pending_starts_at = expires_at, updated_at = now()
			WHERE id = $1`, *existingID, planID, snap.Name, nextLimit, snap.DurationSeconds, snap.PriceMicro)
		return err
	default:
		nextExpiry := billing.ExtendFrom(now, expires, duration)
		keep := existingLimit
		if billing.Compare(current, incoming) >= 0 {
			keep = nextLimit
		}
		_, err = tx.Exec(ctx, `
			UPDATE subscriptions
			SET plan_id = $2, campaign_limit = $3, duration_seconds = $4, price_micro = $5, plan_name = $6,
			    expires_at = $7, source = $8, status = 'active',
			    pending_plan_id = NULL, pending_plan_name = NULL, pending_campaign_limit = NULL,
			    pending_duration_seconds = NULL, pending_price_micro = NULL, pending_starts_at = NULL,
			    updated_at = now()
			WHERE id = $1`, *existingID, planID, keep, snap.DurationSeconds, snap.PriceMicro, snap.Name, nextExpiry, source)
		if err != nil {
			return err
		}
		return s.restoreCampaigns(ctx, tx, userID, keep)
	}
}

func (s *Service) restoreCampaigns(ctx context.Context, tx pgx.Tx, userID uuid.UUID, limit *int32) error {
	if _, err := tx.Exec(ctx, `
		UPDATE campaigns SET status = 'active', updated_at = now()
		WHERE user_id = $1 AND status = 'expired' AND suspended_by_admin = false`, userID); err != nil {
		return err
	}
	return pauseExcess(ctx, tx, userID, limit)
}

func pauseExcess(ctx context.Context, tx pgx.Tx, userID uuid.UUID, limit *int32) error {
	if limit == nil {
		return nil
	}
	rows, err := tx.Query(ctx, `
		SELECT id, status FROM campaigns
		WHERE user_id = $1 AND status <> 'deleted'
		ORDER BY created_at ASC`, userID)
	if err != nil {
		return err
	}
	defer rows.Close()
	type row struct {
		id     uuid.UUID
		status string
	}
	var items []row
	for rows.Next() {
		var item row
		if err := rows.Scan(&item.id, &item.status); err != nil {
			return err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i, item := range items {
		if i < int(*limit) || item.status != "active" {
			continue
		}
		if _, err := tx.Exec(ctx, `UPDATE campaigns SET status = 'paused', updated_at = now() WHERE id = $1`, item.id); err != nil {
			return err
		}
	}
	return nil
}

// ExpireInvoices closes unpaid invoices after their deadline and recycles
// watch-only addresses that stayed unused 24h past expiration with zero transactions.
func (s *Service) ExpireInvoices(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `
		UPDATE payment_invoices
		SET status = CASE WHEN received_micro > 0 THEN 'manual_review' ELSE 'expired' END, updated_at = now()
		WHERE expires_at <= now() AND status IN ('pending', 'detected', 'confirming', 'underpaid')`); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE wallet_addresses w
		SET status = 'available', assigned_invoice_id = NULL
		FROM payment_invoices inv
		WHERE w.assigned_invoice_id = inv.id
		  AND w.status = 'assigned'
		  AND inv.status IN ('expired', 'cancelled')
		  AND inv.received_micro = 0
		  AND inv.expires_at < now() - interval '24 hours'
		  AND NOT EXISTS (SELECT 1 FROM blockchain_transactions bt WHERE bt.invoice_id = inv.id)`)
	return err
}

// ExpireSubscriptions disables subscription-dependent campaigns when time runs out.
func (s *Service) ExpireSubscriptions(ctx context.Context) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, user_id, pending_plan_id, pending_plan_name, pending_campaign_limit, pending_duration_seconds, pending_price_micro, expires_at
			FROM subscriptions
			WHERE status = 'active' AND expires_at <= now()
			FOR UPDATE`)
		if err != nil {
			return err
		}
		defer rows.Close()
		type due struct {
			id, userID uuid.UUID
			pending    *uuid.UUID
			name       *string
			limit      *int32
			duration   *int32
			price      *int64
			expires    time.Time
		}
		var items []due
		for rows.Next() {
			var item due
			if err := rows.Scan(&item.id, &item.userID, &item.pending, &item.name, &item.limit, &item.duration, &item.price, &item.expires); err != nil {
				return err
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, item := range items {
			if item.pending != nil && item.duration != nil && item.price != nil && item.name != nil {
				nextExpiry := item.expires.Add(time.Duration(*item.duration) * time.Second)
				if _, err := tx.Exec(ctx, `
					UPDATE subscriptions
					SET plan_id = $2, plan_name = $3, campaign_limit = $4, duration_seconds = $5, price_micro = $6,
					    starts_at = $7, expires_at = $8, status = 'active',
					    pending_plan_id = NULL, pending_plan_name = NULL, pending_campaign_limit = NULL,
					    pending_duration_seconds = NULL, pending_price_micro = NULL, pending_starts_at = NULL, updated_at = now()
					WHERE id = $1`, item.id, item.pending, *item.name, item.limit, *item.duration, *item.price, item.expires, nextExpiry); err != nil {
					return err
				}
				if err := pauseExcess(ctx, tx, item.userID, item.limit); err != nil {
					return err
				}
				continue
			}
			if _, err := tx.Exec(ctx, `UPDATE subscriptions SET status = 'expired', updated_at = now() WHERE id = $1`, item.id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE campaigns SET status = 'expired', updated_at = now() WHERE user_id = $1 AND status = 'active'`, item.userID); err != nil {
				return err
			}
		}
		return nil
	})
}

// GrantSubscription applies an administrative entitlement without a blockchain receipt.
func (s *Service) GrantSubscription(ctx context.Context, actor, userID, planID uuid.UUID) error {
	plan, err := scanPlan(s.pool.QueryRow(ctx, `SELECT id, code, display_name, duration, duration_seconds, campaign_limit, price_micro, enabled, display_order, created_at, updated_at FROM plans WHERE id = $1`, planID))
	if err != nil {
		return fail(404, "not_found", "Plan not found")
	}
	snap := planSnapshot{PlanID: plan.ID.String(), Code: plan.Code, Name: plan.DisplayName, Duration: plan.Duration, DurationSeconds: plan.DurationSeconds, CampaignLimit: plan.CampaignLimit, PriceMicro: plan.PriceMicro}
	raw, _ := json.Marshal(snap)
	err = s.tx(ctx, func(tx pgx.Tx) error {
		return s.activateSnapshot(ctx, tx, userID, raw, "admin")
	})
	if err != nil {
		return err
	}
	return s.audit(ctx, s.pool, &actor, "subscription.grant", "user", userID.String(), "", map[string]any{"plan_id": planID.String(), "amount": money.Format(plan.PriceMicro)})
}

// ExtendSubscription adds the plan duration without lowering the current limit.
func (s *Service) ExtendSubscription(ctx context.Context, actor, userID uuid.UUID, days int) error {
	if days < 1 || days > 365 {
		return fail(422, "invalid_duration", "Extension must be between 1 and 365 days")
	}
	err := s.tx(ctx, func(tx pgx.Tx) error {
		var id uuid.UUID
		var status string
		var expires *time.Time
		err := tx.QueryRow(ctx, `
			SELECT id, status, expires_at FROM subscriptions
			WHERE user_id = $1 AND status IN ('active', 'expired', 'suspended')
			ORDER BY created_at DESC LIMIT 1 FOR UPDATE`, userID).Scan(&id, &status, &expires)
		if err != nil {
			return fail(404, "not_found", "No subscription to extend")
		}
		base := time.Now().UTC()
		if expires != nil && expires.After(base) {
			base = *expires
		}
		next := base.Add(time.Duration(days) * 24 * time.Hour)
		nextStatus := status
		if status == "expired" {
			nextStatus = "active"
		}
		if _, err := tx.Exec(ctx, `UPDATE subscriptions SET expires_at = $2, status = $3, updated_at = now() WHERE id = $1`, id, next, nextStatus); err != nil {
			return err
		}
		if nextStatus == "active" {
			var limit *int32
			_ = tx.QueryRow(ctx, `SELECT campaign_limit FROM subscriptions WHERE id = $1`, id).Scan(&limit)
			return s.restoreCampaigns(ctx, tx, userID, limit)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.audit(ctx, s.pool, &actor, "subscription.extend", "user", userID.String(), "", map[string]any{"days": days})
}

// AdminGetInvoice loads any invoice for an administrator.
func (s *Service) AdminGetInvoice(ctx context.Context, id uuid.UUID) (Invoice, error) {
	return s.adminInvoice(ctx, id)
}

func (s *Service) adminInvoice(ctx context.Context, id uuid.UUID) (Invoice, error) {
	var invoice Invoice
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, plan_id, status, amount_micro, received_micro, network, token_contract, deposit_address, expires_at, plan_snapshot, confirmed_at, created_at
		FROM payment_invoices WHERE id = $1`, id).Scan(
		&invoice.ID, &invoice.UserID, &invoice.PlanID, &invoice.Status, &invoice.AmountMicro, &invoice.ReceivedMicro, &invoice.Network, &invoice.TokenContract, &invoice.DepositAddress, &invoice.ExpiresAt, &invoice.PlanSnapshot, &invoice.ConfirmedAt, &invoice.CreatedAt)
	if err != nil {
		return Invoice{}, fail(404, "not_found", "Invoice not found")
	}
	invoice.Transactions, _ = s.invoiceTransactions(ctx, invoice.ID)
	return invoice, nil
}
