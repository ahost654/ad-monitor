package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

// ScanTron pulls official USDT transfer events. It does not sign transactions.
func (s *Service) ScanTron(ctx context.Context) error {
	var checkpoint string
	_ = s.pool.QueryRow(ctx, `SELECT checkpoint FROM blockchain_scan_checkpoints WHERE network = $1`, s.cfg.PaymentNetwork).Scan(&checkpoint)
	if checkpoint == "" {
		checkpoint = fmt.Sprintf("%d", time.Now().Add(-time.Hour).UnixMilli())
	}
	endpoint := fmt.Sprintf("%s/v1/contracts/%s/events?event_name=Transfer&only_confirmed=true&limit=100&min_block_timestamp=%s",
		s.cfg.TronAPIURL, s.cfg.USDTContract, checkpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	if s.cfg.TronAPIKey != "" {
		req.Header.Set("TRON-PRO-API-KEY", s.cfg.TronAPIKey)
	}
	client := &http.Client{Timeout: 20 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("tron api status %d", res.StatusCode)
	}
	latest, _ := s.tronLatestBlock(ctx, client)
	transfers, err := payments.ParseTronGridEvents(body, s.cfg.PaymentNetwork, s.cfg.USDTContract, latest)
	if err != nil {
		return err
	}
	var maxStamp int64
	fmt.Sscan(checkpoint, &maxStamp)
	for _, transfer := range transfers {
		if err := s.ApplyTransfer(ctx, transfer); err != nil {
			return err
		}
		if stamp := transfer.BlockTime.UnixMilli(); stamp > maxStamp {
			maxStamp = stamp
		}
	}
	if len(transfers) > 0 {
		overlap := maxStamp - 60_000
		if overlap < 0 {
			overlap = 0
		}
		_, err = s.pool.Exec(ctx, `
			INSERT INTO blockchain_scan_checkpoints (network, checkpoint, updated_at)
			VALUES ($1, $2, now())
			ON CONFLICT (network) DO UPDATE SET checkpoint = EXCLUDED.checkpoint, updated_at = now()`,
			s.cfg.PaymentNetwork, fmt.Sprintf("%d", overlap))
		return err
	}
	return nil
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
