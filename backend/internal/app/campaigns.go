package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"adtrafficmonitor/internal/billing"
	"adtrafficmonitor/internal/netpolicy"
	"adtrafficmonitor/internal/secret"
)

// ListCampaigns returns the caller's campaigns.
func (s *Service) ListCampaigns(ctx context.Context, userID uuid.UUID) ([]Campaign, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id, c.user_id, c.public_id, c.name, c.website_url, c.destination_url, c.status,
		       COALESCE(SUM(d.visits), 0), c.created_at, c.updated_at
		FROM campaigns c
		LEFT JOIN campaign_daily_stats d ON d.campaign_id = c.id
		WHERE c.user_id = $1 AND c.status <> 'deleted'
		GROUP BY c.id
		ORDER BY c.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectCampaigns(rows)
}

// CreateCampaign stores two URLs and generates integration credentials.
func (s *Service) CreateCampaign(ctx context.Context, userID uuid.UUID, website, destination string) (Campaign, string, error) {
	website, err := netpolicy.ValidatePublicURL(website)
	if err != nil {
		return Campaign{}, "", fail(422, "invalid_url", err.Error())
	}
	destination, err = netpolicy.ValidatePublicURL(destination)
	if err != nil {
		return Campaign{}, "", fail(422, "invalid_url", err.Error())
	}
	publicID, err := randomID("cmp_")
	if err != nil {
		return Campaign{}, "", err
	}
	keyID, err := randomID("ck_")
	if err != nil {
		return Campaign{}, "", err
	}
	secretRaw, err := randomID("cs_")
	if err != nil {
		return Campaign{}, "", err
	}
	enc, err := secret.Encrypt(s.cfg.EncryptionKey, []byte(secretRaw))
	if err != nil {
		return Campaign{}, "", err
	}
	parsed, _ := url.Parse(website)
	name := parsed.Hostname() + " · " + publicID[4:8]
	var campaign Campaign
	err = s.tx(ctx, func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&status); err != nil {
			return err
		}
		if status != "active" {
			return fail(403, "account", "Verify and activate your account before creating a campaign")
		}
		var subStatus string
		var expires time.Time
		var limit *int32
		err := tx.QueryRow(ctx, `
			SELECT status, expires_at, campaign_limit FROM subscriptions
			WHERE user_id = $1 AND status = 'active' FOR UPDATE`, userID).Scan(&subStatus, &expires, &limit)
		if err != nil || !expires.After(time.Now()) {
			return fail(402, "subscription_required", "An active subscription is required")
		}
		var used int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM campaigns WHERE user_id = $1 AND status <> 'deleted'`, userID).Scan(&used); err != nil {
			return err
		}
		if !billing.CanCreate(limitValue(limit), used) {
			return fail(402, "campaign_limit", "This subscription has no remaining campaign capacity")
		}
		row := tx.QueryRow(ctx, `
			INSERT INTO campaigns (user_id, public_id, name, website_url, destination_url, status)
			VALUES ($1, $2, $3, $4, $5, 'active')
			RETURNING id, user_id, public_id, name, website_url, destination_url, status, created_at, updated_at`,
			userID, publicID, name, website, destination)
		if err := row.Scan(&campaign.ID, &campaign.UserID, &campaign.PublicID, &campaign.Name, &campaign.WebsiteURL, &campaign.DestinationURL, &campaign.Status, &campaign.CreatedAt, &campaign.UpdatedAt); err != nil {
			return err
		}
		hint := secretRaw
		if len(hint) > 4 {
			hint = hint[len(hint)-4:]
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO campaign_credentials (campaign_id, key_id, secret_encrypted, secret_hint)
			VALUES ($1, $2, $3, $4)`, campaign.ID, keyID, enc, hint)
		return err
	})
	if err != nil {
		return Campaign{}, "", err
	}
	_ = s.audit(ctx, s.pool, &userID, "campaign.create", "campaign", campaign.ID.String(), "", map[string]any{"public_id": publicID})
	return campaign, secretRaw, nil
}

// GetCampaign returns one owned campaign.
func (s *Service) GetCampaign(ctx context.Context, userID, id uuid.UUID) (Campaign, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT c.id, c.user_id, c.public_id, c.name, c.website_url, c.destination_url, c.status,
		       COALESCE(SUM(d.visits), 0), c.created_at, c.updated_at
		FROM campaigns c
		LEFT JOIN campaign_daily_stats d ON d.campaign_id = c.id
		WHERE c.id = $1 AND c.user_id = $2 AND c.status <> 'deleted'
		GROUP BY c.id`, id, userID)
	var campaign Campaign
	err := row.Scan(&campaign.ID, &campaign.UserID, &campaign.PublicID, &campaign.Name, &campaign.WebsiteURL, &campaign.DestinationURL, &campaign.Status, &campaign.Visits, &campaign.CreatedAt, &campaign.UpdatedAt)
	if err != nil {
		return Campaign{}, fail(404, "not_found", "Campaign not found")
	}
	return campaign, nil
}

// UpdateCampaign changes the two customer URLs.
func (s *Service) UpdateCampaign(ctx context.Context, userID, id uuid.UUID, website, destination string) (Campaign, error) {
	website, err := netpolicy.ValidatePublicURL(website)
	if err != nil {
		return Campaign{}, fail(422, "invalid_url", err.Error())
	}
	destination, err = netpolicy.ValidatePublicURL(destination)
	if err != nil {
		return Campaign{}, fail(422, "invalid_url", err.Error())
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE campaigns SET website_url = $3, destination_url = $4, updated_at = now()
		WHERE id = $1 AND user_id = $2 AND status <> 'deleted'`, id, userID, website, destination)
	if err != nil {
		return Campaign{}, err
	}
	if tag.RowsAffected() == 0 {
		return Campaign{}, fail(404, "not_found", "Campaign not found")
	}
	return s.GetCampaign(ctx, userID, id)
}

// SetCampaignStatus pauses, resumes, or soft-deletes an owned campaign.
func (s *Service) SetCampaignStatus(ctx context.Context, userID, id uuid.UUID, status string) error {
	if status == "active" {
		var current string
		var suspended bool
		err := s.pool.QueryRow(ctx, `SELECT status, suspended_by_admin FROM campaigns WHERE id = $1 AND user_id = $2 AND status <> 'deleted'`, id, userID).Scan(&current, &suspended)
		if err != nil {
			return fail(404, "not_found", "Campaign not found")
		}
		if suspended || current == "suspended" {
			return fail(403, "suspended", "An administrator suspended this campaign")
		}
		var subOK bool
		_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscriptions WHERE user_id = $1 AND status = 'active' AND expires_at > now())`, userID).Scan(&subOK)
		if !subOK {
			return fail(402, "subscription_required", "Resume requires an active subscription")
		}
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE campaigns
		SET status = $3, deleted_at = CASE WHEN $3 = 'deleted' THEN now() ELSE deleted_at END, updated_at = now()
		WHERE id = $1 AND user_id = $2 AND status <> 'deleted' AND suspended_by_admin = false`, id, userID, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fail(404, "not_found", "Campaign not found")
	}
	_ = s.audit(ctx, s.pool, &userID, "campaign."+status, "campaign", id.String(), "", nil)
	return nil
}

// IntegrationInstructions returns the customer install material.
func (s *Service) IntegrationInstructions(ctx context.Context, userID, id uuid.UUID) (map[string]any, error) {
	var keyID, enc, hint, publicID, website, destination, status string
	err := s.pool.QueryRow(ctx, `
		SELECT cred.key_id, cred.secret_encrypted, cred.secret_hint, c.public_id, c.website_url, c.destination_url, c.status
		FROM campaigns c
		JOIN campaign_credentials cred ON cred.campaign_id = c.id
		WHERE c.id = $1 AND c.user_id = $2 AND c.status <> 'deleted'`, id, userID).
		Scan(&keyID, &enc, &hint, &publicID, &website, &destination, &status)
	if err != nil {
		return nil, fail(404, "not_found", "Campaign not found")
	}
	raw, err := secret.Decrypt(s.cfg.EncryptionKey, enc)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"public_id":       publicID,
		"key_id":          keyID,
		"secret":          string(raw),
		"secret_hint":     hint,
		"website_url":     website,
		"destination_url": destination,
		"status":          status,
		"api_base":        s.cfg.AppURL,
		"snippet": "<?php\nrequire __DIR__ . '/atm-monitor.php';\natm_monitor(getenv('ATM_API_BASE') ?: '" + s.cfg.AppURL + "', '" + keyID + "', '" + string(raw) + "');\n",
	}, nil
}

// RotateCredential replaces the integration secret.
func (s *Service) RotateCredential(ctx context.Context, userID, id uuid.UUID) (string, error) {
	secretRaw, err := randomID("cs_")
	if err != nil {
		return "", err
	}
	enc, err := secret.Encrypt(s.cfg.EncryptionKey, []byte(secretRaw))
	if err != nil {
		return "", err
	}
	hint := secretRaw[len(secretRaw)-4:]
	tag, err := s.pool.Exec(ctx, `
		UPDATE campaign_credentials cred
		SET secret_encrypted = $3, secret_hint = $4, rotated_at = now()
		FROM campaigns c
		WHERE cred.campaign_id = c.id AND c.id = $1 AND c.user_id = $2 AND c.status <> 'deleted'`,
		id, userID, enc, hint)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 0 {
		return "", fail(404, "not_found", "Campaign not found")
	}
	_ = s.audit(ctx, s.pool, &userID, "campaign.rotate_credentials", "campaign", id.String(), "", nil)
	return secretRaw, nil
}

// AdminCampaignStats returns aggregates for any campaign.
func (s *Service) AdminCampaignStats(ctx context.Context, id uuid.UUID, from, to time.Time) (map[string]any, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campaigns WHERE id = $1)`, id).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, fail(404, "not_found", "Campaign not found")
	}
	return s.statsFor(ctx, id, from, to)
}

func collectCampaigns(rows pgx.Rows) ([]Campaign, error) {
	items := []Campaign{}
	for rows.Next() {
		var campaign Campaign
		if err := rows.Scan(&campaign.ID, &campaign.UserID, &campaign.PublicID, &campaign.Name, &campaign.WebsiteURL, &campaign.DestinationURL, &campaign.Status, &campaign.Visits, &campaign.CreatedAt, &campaign.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, campaign)
	}
	return items, rows.Err()
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(buf), nil
}
