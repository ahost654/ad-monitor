package app

import (
	"context"
	"encoding/json"
	"math"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"adtrafficmonitor/internal/billing"
	"adtrafficmonitor/internal/classifier"
	"adtrafficmonitor/internal/netpolicy"
	"adtrafficmonitor/internal/secpolicy"
	"adtrafficmonitor/internal/secret"
)

// Decision is the integration response. Destination routing does not vary by client identity
// and never conceals content from advertising reviewers.
type Decision struct {
	Redirect        bool               `json:"redirect"`
	AccessDenied    bool               `json:"access_denied"`
	Destination     string             `json:"destination,omitempty"`
	Reason          string             `json:"reason"`
	DenialReason    string             `json:"denial_reason,omitempty"`
	MatchedRuleID   string             `json:"matched_rule_id,omitempty"`
	MatchedRuleName string             `json:"matched_rule_name,omitempty"`
	IncidentID      string             `json:"incident_id,omitempty"`
	SupportURL      string             `json:"support_url,omitempty"`
	Classification  *classifier.Result `json:"classification,omitempty"`
}

type ingestBody struct {
	Type        string            `json:"type"`
	PageURL     string            `json:"page_url"`
	RequestPath string            `json:"request_path"`
	UserAgent   string            `json:"user_agent"`
	Country     string            `json:"country"`
	VisitorIP   string            `json:"visitor_ip"`
	Headers     map[string]string `json:"headers,omitempty"`
}

// IngestEvent authenticates a customer integration, classifies traffic, verifies claimed crawlers,
// enforces global bot protection and configured security policies uniformly, and returns a transparent decision.
func (s *Service) IngestEvent(ctx context.Context, key, timestamp, signature string, body []byte, ip string) (Decision, error) {
	unix, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || math.Abs(float64(time.Now().Unix()-unix)) > 300 {
		return Decision{Reason: "unauthorized"}, fail(401, "unauthorized", "Integration signature is invalid")
	}
	var campaignID uuid.UUID
	var userID uuid.UUID
	var enc, publicID, website, destination, campaignStatus, userStatus string
	err = s.pool.QueryRow(ctx, `
		SELECT c.id, c.user_id, cred.secret_encrypted, c.public_id, c.website_url, c.destination_url, c.status, u.status
		FROM campaign_credentials cred
		JOIN campaigns c ON c.id = cred.campaign_id
		JOIN users u ON u.id = c.user_id
		WHERE cred.key_id = $1`, key).Scan(&campaignID, &userID, &enc, &publicID, &website, &destination, &campaignStatus, &userStatus)
	if err != nil {
		return Decision{Reason: "unauthorized"}, fail(401, "unauthorized", "Integration signature is invalid")
	}
	rawSecret, err := secret.Decrypt(s.cfg.EncryptionKey, enc)
	if err != nil || !secret.VerifyHMAC(string(rawSecret), timestamp+"."+string(body), signature) {
		return Decision{Reason: "unauthorized"}, fail(401, "unauthorized", "Integration signature is invalid")
	}
	limit := s.settingInt(ctx, "integration_rate_limit", 120)
	if err := s.allow(ctx, "integration:"+campaignID.String(), limit, time.Minute); err != nil {
		incidentID := uuid.New()
		denialReason := "Integration request rate limit exceeded"
		reqPath := "/"
		var p ingestBody
		if json.Unmarshal(body, &p) == nil {
			reqPath = classifier.CanonicalRequestPath(p.PageURL, p.RequestPath)
		}
		return Decision{
			AccessDenied: true,
			Reason:       "rate_limited",
			DenialReason: denialReason,
			IncidentID:   incidentID.String(),
			SupportURL:   buildSupportURL(s.cfg.AppURL, incidentID.String(), publicID, "rate_limited", "", reqPath),
		}, nil
	}
	var payload ingestBody
	_ = json.Unmarshal(body, &payload)
	if payload.PageURL != "" {
		page, err := url.Parse(payload.PageURL)
		site, siteErr := url.Parse(website)
		if err != nil || siteErr != nil || !strings.EqualFold(page.Hostname(), site.Hostname()) {
			return Decision{Reason: "origin"}, nil
		}
	}

	effectiveIP := ip
	if normVisitor := netpolicy.NormalizeIP(payload.VisitorIP); normVisitor != "" {
		effectiveIP = normVisitor
	} else if normTransport := netpolicy.NormalizeIP(ip); normTransport != "" {
		effectiveIP = normTransport
	}

	var geoFn func(netip.Addr) string
	if s.geoLookup != nil {
		geoFn = s.geoLookup.Country
	}
	proxyRanges := s.proxyPrefixes(ctx)
	uaRules := s.activeSuspiciousUARules(ctx)
	cls := classifier.Classify(
		effectiveIP,
		payload.UserAgent,
		payload.Country,
		geoFn,
		proxyRanges,
		uaRules,
		payload.Headers,
		payload.PageURL,
		payload.RequestPath,
	)

	var parsedAddr netip.Addr
	if cls.NormalizedIP != "" {
		parsedAddr, _ = netip.ParseAddr(cls.NormalizedIP)
	}
	if s.crawlerVerifier != nil {
		cls.CrawlerProvider, cls.CrawlerVerified = s.crawlerVerifier.Verify(ctx, payload.UserAgent, parsedAddr)
	}

	var subStatus string
	var subExpires time.Time
	hasSub := s.pool.QueryRow(ctx, `
		SELECT status, expires_at FROM subscriptions
		WHERE user_id = $1 AND status IN ('active', 'suspended')
		ORDER BY created_at DESC LIMIT 1`, userID).Scan(&subStatus, &subExpires) == nil

	allowedByIP, blockedByIP := s.checkIPLists(ctx, cls.NormalizedIP)
	botProtection := s.settingBoolDefault(ctx, "bot_protection_enabled", true)
	rules := s.activeSecurityRules(ctx, campaignID)
	outcome := evaluateTrafficAccess(
		userStatus, campaignStatus, subStatus, subExpires, hasSub,
		allowedByIP, blockedByIP, botProtection,
		rules, cls, payload.UserAgent, parsedAddr, time.Now().UTC(),
	)
	redirect := outcome.Redirect
	reason := outcome.Reason
	accessDenied := outcome.AccessDenied
	denialReason := outcome.DenialReason
	matchedRuleID := outcome.MatchedRuleID
	matchedRuleIDStr := outcome.MatchedRuleIDStr
	matchedRuleName := outcome.MatchedRuleName

	kind := "visit"
	if accessDenied || reason == "blocked" || reason == "rate_limited" {
		kind = "blocked"
	} else if redirect {
		kind = "destination"
	}

	incidentID := uuid.New()
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO traffic_events (
			incident_id, campaign_id, kind, country, device, browser, ip_hash,
			ip_version, is_bot, crawler_provider, crawler_verified, is_proxy, is_empty_ua,
			is_suspicious_ua, request_path, matched_rule_id, matched_rule_name, denial_reason
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
		incidentID, campaignID, kind, cls.Country, cls.Device, cls.Browser, s.ipHash(cls.NormalizedIP),
		cls.IPVersion, cls.IsBot, cls.CrawlerProvider, cls.CrawlerVerified, cls.IsProxy, cls.IsEmptyUA,
		cls.IsSuspiciousUA, cls.RequestPath, matchedRuleID, matchedRuleName, denialReason,
	)

	decision := Decision{
		Redirect:        redirect,
		AccessDenied:    accessDenied,
		Reason:          reason,
		DenialReason:    denialReason,
		MatchedRuleID:   matchedRuleIDStr,
		MatchedRuleName: matchedRuleName,
		IncidentID:      incidentID.String(),
		Classification:  &cls,
	}
	if accessDenied {
		decision.SupportURL = buildSupportURL(s.cfg.AppURL, incidentID.String(), publicID, denialReason, matchedRuleName, cls.RequestPath)
	}
	if redirect {
		decision.Destination = destination
	}
	return decision, nil
}

func (s *Service) checkIPLists(ctx context.Context, ip string) (allowed bool, blocked bool) {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false, false
	}
	addr = addr.Unmap()
	_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ip_allowlist WHERE cidr >>= $1::inet)`, addr.String()).Scan(&allowed)
	if allowed {
		return true, false
	}
	_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ip_blocklist WHERE cidr >>= $1::inet)`, addr.String()).Scan(&blocked)
	return false, blocked
}

type trafficAccessOutcome struct {
	Redirect         bool
	AccessDenied     bool
	Reason           string
	DenialReason     string
	MatchedRuleID    *uuid.UUID
	MatchedRuleIDStr string
	MatchedRuleName  string
}

// evaluateTrafficAccess executes billing eligibility, IP blocklist, security policy rules,
// and default global bot protection uniformly across visitors and verified crawlers.
func evaluateTrafficAccess(
	userStatus, campaignStatus, subStatus string,
	subExpires time.Time,
	hasSub, allowedByIP, blockedByIP, botProtectionEnabled bool,
	rules []secpolicy.Rule,
	cls classifier.Result,
	rawUA string,
	parsedAddr netip.Addr,
	now time.Time,
) trafficAccessOutcome {
	redirect, reason := billing.DecideAccess(userStatus, campaignStatus, subStatus, subExpires, hasSub, blockedByIP, now)
	out := trafficAccessOutcome{
		Redirect: redirect,
		Reason:   reason,
	}
	if reason == "blocked" {
		out.AccessDenied = true
		out.DenialReason = "Visitor IP matched global blocklist"
		out.MatchedRuleName = "Global IP Blocklist"
		return out
	}
	if !redirect || allowedByIP {
		return out
	}
	eval := secpolicy.Evaluate(rules, cls, rawUA, parsedAddr)
	if eval.Matched && eval.Action == "deny" {
		if rid, err := uuid.Parse(eval.RuleID); err == nil {
			out.MatchedRuleID = &rid
		}
		out.MatchedRuleIDStr = eval.RuleID
		out.MatchedRuleName = eval.RuleName
		out.Redirect = false
		out.AccessDenied = true
		out.Reason = "policy_denied"
		out.DenialReason = eval.DenialReason
		return out
	}
	if botProtectionEnabled && cls.IsBot && !cls.CrawlerVerified {
		out.Redirect = false
		out.AccessDenied = true
		out.Reason = "bot_blocked"
		out.MatchedRuleName = "Global Bot Protection"
		if cls.CrawlerProvider != "" {
			out.DenialReason = "Automated bot traffic blocked: claimed crawler IP could not be verified"
		} else {
			out.DenialReason = "Automated bot traffic is blocked by global bot protection"
		}
		return out
	}
	if eval.Matched && eval.Action == "allow" {
		if rid, err := uuid.Parse(eval.RuleID); err == nil {
			out.MatchedRuleID = &rid
		}
		out.MatchedRuleIDStr = eval.RuleID
		out.MatchedRuleName = eval.RuleName
	}
	return out
}

// AggregateTraffic folds raw events into hourly, daily, and dimension stats.
func (s *Service) AggregateTraffic(ctx context.Context) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			CREATE TEMP TABLE agg_batch ON COMMIT DROP AS
			SELECT * FROM traffic_events WHERE aggregated = false ORDER BY id LIMIT 5000`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO campaign_hourly_stats (campaign_id, bucket, visits, destination_visits, blocked)
			SELECT campaign_id, date_trunc('hour', occurred_at),
			       count(*) FILTER (WHERE kind IN ('visit', 'destination') AND NOT is_bot AND device <> 'bot'),
			       count(*) FILTER (WHERE kind = 'destination' AND NOT is_bot AND device <> 'bot'),
			       count(*) FILTER (WHERE kind = 'blocked')
			FROM agg_batch GROUP BY 1, 2
			ON CONFLICT (campaign_id, bucket) DO UPDATE
			SET visits = campaign_hourly_stats.visits + EXCLUDED.visits,
			    destination_visits = campaign_hourly_stats.destination_visits + EXCLUDED.destination_visits,
			    blocked = campaign_hourly_stats.blocked + EXCLUDED.blocked`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO campaign_daily_stats (campaign_id, bucket, visits, destination_visits, blocked)
			SELECT campaign_id, occurred_at::date,
			       count(*) FILTER (WHERE kind IN ('visit', 'destination') AND NOT is_bot AND device <> 'bot'),
			       count(*) FILTER (WHERE kind = 'destination' AND NOT is_bot AND device <> 'bot'),
			       count(*) FILTER (WHERE kind = 'blocked')
			FROM agg_batch GROUP BY 1, 2
			ON CONFLICT (campaign_id, bucket) DO UPDATE
			SET visits = campaign_daily_stats.visits + EXCLUDED.visits,
			    destination_visits = campaign_daily_stats.destination_visits + EXCLUDED.destination_visits,
			    blocked = campaign_daily_stats.blocked + EXCLUDED.blocked`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO campaign_dimension_daily (campaign_id, bucket, dimension, value, visits)
			SELECT campaign_id, occurred_at::date, dimension, value, count(*)
			FROM (
				SELECT campaign_id, occurred_at, 'country' AS dimension, country AS value FROM agg_batch WHERE country <> '' AND NOT is_bot AND device <> 'bot' AND kind IN ('visit', 'destination')
				UNION ALL
				SELECT campaign_id, occurred_at, 'device', device FROM agg_batch WHERE device <> '' AND NOT is_bot AND device <> 'bot' AND kind IN ('visit', 'destination')
				UNION ALL
				SELECT campaign_id, occurred_at, 'browser', browser FROM agg_batch WHERE browser <> '' AND NOT is_bot AND device <> 'bot' AND kind IN ('visit', 'destination')
				UNION ALL
				SELECT campaign_id, occurred_at, 'ip_version', ip_version FROM agg_batch WHERE ip_version <> '' AND NOT is_bot AND device <> 'bot' AND kind IN ('visit', 'destination')
			) dims
			GROUP BY 1, 2, 3, 4
			ON CONFLICT (campaign_id, bucket, dimension, value) DO UPDATE
			SET visits = campaign_dimension_daily.visits + EXCLUDED.visits`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE traffic_events SET aggregated = true
			WHERE id IN (SELECT id FROM agg_batch)`)
		return err
	})
}

// RetainTraffic deletes raw events after the configured retention window.
func (s *Service) RetainTraffic(ctx context.Context) error {
	days := s.settingInt(ctx, "retention_days", 30)
	if days < 1 {
		days = 30
	}
	_, err := s.pool.Exec(ctx, `
		DELETE FROM traffic_events
		WHERE aggregated = true AND occurred_at < now() - make_interval(days => $1)`, days)
	return err
}

// CampaignStats returns aggregated series for an owned campaign.
func (s *Service) CampaignStats(ctx context.Context, userID, id uuid.UUID, from, to time.Time) (map[string]any, error) {
	if _, err := s.GetCampaign(ctx, userID, id); err != nil {
		return nil, err
	}
	return s.statsFor(ctx, id, from, to)
}

func (s *Service) statsFor(ctx context.Context, id uuid.UUID, from, to time.Time) (map[string]any, error) {
	if to.IsZero() {
		to = time.Now().UTC()
	}
	if from.IsZero() {
		from = to.AddDate(0, 0, -30)
	}
	var visits, destinations, blocked int64
	_ = s.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(visits),0), COALESCE(SUM(destination_visits),0), COALESCE(SUM(blocked),0)
		FROM campaign_daily_stats WHERE campaign_id = $1 AND bucket >= $2::date AND bucket <= $3::date`, id, from, to).
		Scan(&visits, &destinations, &blocked)
	daily := s.series(ctx, `
		SELECT bucket::text, visits, destination_visits FROM campaign_daily_stats
		WHERE campaign_id = $1 AND bucket >= $2::date AND bucket <= $3::date ORDER BY bucket`, id, from, to)
	hourly := s.series(ctx, `
		SELECT to_char(bucket AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:00:00"Z"'), visits, destination_visits
		FROM campaign_hourly_stats
		WHERE campaign_id = $1 AND bucket >= $2 AND bucket <= $3 ORDER BY bucket`, id, from, to)
	var bots, proxies, emptyUA, suspiciousUA, deniedEvents int64
	_ = s.pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE is_bot),
			count(*) FILTER (WHERE is_proxy),
			count(*) FILTER (WHERE is_empty_ua),
			count(*) FILTER (WHERE is_suspicious_ua),
			count(*) FILTER (WHERE kind = 'blocked')
		FROM traffic_events
		WHERE campaign_id = $1 AND occurred_at::date >= $2::date AND occurred_at::date <= $3::date`,
		id, from, to).Scan(&bots, &proxies, &emptyUA, &suspiciousUA, &deniedEvents)
	return map[string]any{
		"visits": visits, "destination_visits": destinations, "blocked": blocked,
		"daily": daily, "hourly": hourly,
		"countries":   s.dims(ctx, id, from, to, "country"),
		"devices":     s.dims(ctx, id, from, to, "device"),
		"browsers":    s.dims(ctx, id, from, to, "browser"),
		"ip_versions": s.dims(ctx, id, from, to, "ip_version"),
		"security_summary": map[string]int64{
			"bots":          bots,
			"proxies":       proxies,
			"empty_ua":      emptyUA,
			"suspicious_ua": suspiciousUA,
			"denied":        deniedEvents,
		},
	}, nil
}

func (s *Service) series(ctx context.Context, query string, args ...any) []map[string]any {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var bucket string
		var visits, destinations int64
		if rows.Scan(&bucket, &visits, &destinations) == nil {
			items = append(items, map[string]any{"bucket": bucket, "visits": visits, "destination_visits": destinations})
		}
	}
	return items
}

func (s *Service) dims(ctx context.Context, id uuid.UUID, from, to time.Time, dimension string) []map[string]any {
	rows, err := s.pool.Query(ctx, `
		SELECT value, COALESCE(SUM(visits),0) FROM campaign_dimension_daily
		WHERE campaign_id = $1 AND dimension = $2 AND bucket >= $3::date AND bucket <= $4::date
		GROUP BY value ORDER BY 2 DESC LIMIT 12`, id, dimension, from, to)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var value string
		var visits int64
		if rows.Scan(&value, &visits) == nil {
			items = append(items, map[string]any{"value": value, "visits": visits})
		}
	}
	return items
}

// CustomerOverview summarizes the signed-in dashboard.
func (s *Service) CustomerOverview(ctx context.Context, userID uuid.UUID) (map[string]any, error) {
	sub, _ := s.CurrentSubscription(ctx, userID)
	var total, active int
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status <> 'deleted'), count(*) FILTER (WHERE status = 'active') FROM campaigns WHERE user_id = $1`, userID).Scan(&total, &active)
	var visits int64
	_ = s.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(d.visits),0) FROM campaign_daily_stats d
		JOIN campaigns c ON c.id = d.campaign_id WHERE c.user_id = $1`, userID).Scan(&visits)
	campaigns, _ := s.ListCampaigns(ctx, userID)
	if len(campaigns) > 5 {
		campaigns = campaigns[:5]
	}
	announcements, _ := s.ListAnnouncements(ctx, false)
	var capacity any
	var remaining any
	if sub != nil {
		capacity = sub.CampaignLimit
		if sub.CampaignLimit == nil {
			remaining = nil
		} else {
			left := int(*sub.CampaignLimit) - total
			if left < 0 {
				left = 0
			}
			remaining = left
		}
	}
	return map[string]any{
		"subscription":     sub,
		"campaigns_total":  total,
		"campaigns_active": active,
		"visits":           visits,
		"capacity":         capacity,
		"remaining":        remaining,
		"recent_campaigns": campaigns,
		"announcements":    announcements,
	}, nil
}
