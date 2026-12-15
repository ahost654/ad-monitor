package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"adtrafficmonitor/internal/payments"
)

// RunOnce executes one recoverable worker pass. Each job is idempotent.
func (s *Service) RunOnce(ctx context.Context) {
	s.job(ctx, "payments.scan", func() error {
		if s.cfg.PaymentProvider == "mock" {
			return s.ScanMock(ctx)
		}
		return s.ScanTron(ctx)
	})
	s.job(ctx, "payments.expire", func() error { return s.ExpireInvoices(ctx) })
	s.job(ctx, "subscriptions.expire", func() error { return s.ExpireSubscriptions(ctx) })
	s.job(ctx, "analytics.aggregate", func() error { return s.AggregateTraffic(ctx) })
	s.job(ctx, "analytics.retain", func() error { return s.RetainTraffic(ctx) })
	s.job(ctx, "email.retry", func() error { return s.RetryEmail(ctx) })
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO settings (key, value, updated_at) VALUES ('worker_heartbeat', to_jsonb(now()), now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`)
}

func (s *Service) job(ctx context.Context, name string, fn func() error) {
	started := time.Now()
	err := fn()
	if err != nil {
		s.log.Error("worker", "job", name, "error", err.Error())
	}
	s.MarkJob(ctx, name, started, err)
}

// Loop runs until the context is cancelled.
func (s *Service) Loop(ctx context.Context) {
	s.RunOnce(ctx)
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.RunOnce(ctx)
		}
	}
}

type openTronInvoice struct {
	depositAddress string
	createdAt      time.Time
}

// ScanTron polls TronGrid per open invoice deposit address for official TRC20 USDT transfers,
// verifies receipt execution status and block confirmations, and applies transfers idempotently.
// It never signs transactions or sweeps funds.
func (s *Service) ScanTron(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (deposit_address) deposit_address, created_at
		FROM payment_invoices
		WHERE network = $1
		  AND status IN ('pending', 'detected', 'confirming', 'underpaid', 'manual_review')
		  AND expires_at > now() - interval '24 hours'
		ORDER BY deposit_address, created_at ASC`, s.cfg.PaymentNetwork)
	if err != nil {
		return err
	}
	var open []openTronInvoice
	for rows.Next() {
		var item openTronInvoice
		if err := rows.Scan(&item.depositAddress, &item.createdAt); err != nil {
			rows.Close()
			return err
		}
		open = append(open, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	if len(open) == 0 {
		return nil
	}

	client := &http.Client{Timeout: 20 * time.Second}
	latestBlock, err := s.tronLatestBlock(ctx, client)
	if err != nil {
		return fmt.Errorf("tron latest block: %w", err)
	}

	for _, inv := range open {
		if err := s.scanTronAddress(ctx, client, inv.depositAddress, inv.createdAt, latestBlock); err != nil {
			return err
		}
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO blockchain_scan_checkpoints (network, checkpoint, updated_at)
		VALUES ($1, $2, now())
		ON CONFLICT (network) DO UPDATE SET checkpoint = EXCLUDED.checkpoint, updated_at = now()`,
		s.cfg.PaymentNetwork, fmt.Sprintf("%d", latestBlock))
	return err
}

func (s *Service) scanTronAddress(ctx context.Context, client *http.Client, address string, createdAt time.Time, latestBlock int64) error {
	minTs := createdAt.Add(-5 * time.Minute).UnixMilli()
	if minTs < 0 {
		minTs = 0
	}
	fingerprint := ""
	for page := 0; page < 5; page++ {
		q := url.Values{}
		q.Set("only_to", "true")
		q.Set("contract_address", s.cfg.USDTContract)
		q.Set("limit", "50")
		q.Set("min_timestamp", fmt.Sprintf("%d", minTs))
		if fingerprint != "" {
			q.Set("fingerprint", fingerprint)
		}
		endpoint := fmt.Sprintf("%s/v1/accounts/%s/transactions/trc20?%s",
			s.cfg.TronAPIURL, url.PathEscape(address), q.Encode())

		body, err := s.tronGet(ctx, client, endpoint)
		if err != nil {
			return err
		}
		transfers, nextFingerprint, err := payments.ParseTronAccountTRC20(body, s.cfg.PaymentNetwork, s.cfg.USDTContract)
		if err != nil {
			return err
		}
		for _, transfer := range transfers {
			if transfer.To != address {
				continue
			}
			receipt, err := s.tronTxInfo(ctx, client, transfer.TxID)
			if err != nil {
				return err
			}
			if !receipt.Found {
				// Transaction not yet finalized in a block or was dropped.
				continue
			}
			transfer.BlockNumber = receipt.BlockNumber
			transfer.Success = receipt.Success
			if latestBlock >= receipt.BlockNumber && receipt.BlockNumber > 0 {
				transfer.Confirmations = int(latestBlock - receipt.BlockNumber + 1)
			}
			if err := s.ApplyTransfer(ctx, transfer); err != nil {
				return err
			}
		}
		if nextFingerprint == "" {
			break
		}
		fingerprint = nextFingerprint
	}
	return nil
}

func (s *Service) tronGet(ctx context.Context, client *http.Client, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if s.cfg.TronAPIKey != "" {
		req.Header.Set("TRON-PRO-API-KEY", s.cfg.TronAPIKey)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("tron api status %d", res.StatusCode)
	}
	return body, nil
}

func (s *Service) tronTxInfo(ctx context.Context, client *http.Client, txID string) (payments.TronTxReceipt, error) {
	payload, _ := json.Marshal(map[string]string{"value": txID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.TronAPIURL+"/wallet/gettransactioninfobyid", bytes.NewReader(payload))
	if err != nil {
		return payments.TronTxReceipt{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.cfg.TronAPIKey != "" {
		req.Header.Set("TRON-PRO-API-KEY", s.cfg.TronAPIKey)
	}
	res, err := client.Do(req)
	if err != nil {
		return payments.TronTxReceipt{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return payments.TronTxReceipt{}, err
	}
	if res.StatusCode >= 300 {
		return payments.TronTxReceipt{}, fmt.Errorf("tron tx info status %d", res.StatusCode)
	}
	return payments.ParseTronTxInfo(body)
}

func (s *Service) tronLatestBlock(ctx context.Context, client *http.Client) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.TronAPIURL+"/wallet/getnowblock", nil)
	if err != nil {
		return 0, err
	}
	if s.cfg.TronAPIKey != "" {
		req.Header.Set("TRON-PRO-API-KEY", s.cfg.TronAPIKey)
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return 0, fmt.Errorf("tron getnowblock status %d", res.StatusCode)
	}
	var payload struct {
		BlockHeader struct {
			RawData struct {
				Number int64 `json:"number"`
			} `json:"raw_data"`
		} `json:"block_header"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return 0, err
	}
	return payload.BlockHeader.RawData.Number, nil
}
