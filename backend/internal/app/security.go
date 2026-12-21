package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"adtrafficmonitor/internal/classifier"
	"adtrafficmonitor/internal/netpolicy"
	"adtrafficmonitor/internal/secpolicy"
)

// SuspiciousUARuleRecord is a stored configurable suspicious user-agent rule.
type SuspiciousUARuleRecord struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Pattern       string    `json:"pattern"`
	MatchType     string    `json:"match_type"`
	CaseSensitive bool      `json:"case_sensitive"`
	Enabled       bool      `json:"enabled"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// SecurityRuleRecord is a stored configurable AND/OR policy rule.
type SecurityRuleRecord struct {
	ID            uuid.UUID                `json:"id"`
	CampaignID    *uuid.UUID               `json:"campaign_id,omitempty"`
	Name          string                   `json:"name"`
	Description   string                   `json:"description"`
	Action        string                   `json:"action"`
	LogicOperator string                   `json:"logic_operator"`
	Conditions    secpolicy.ConditionGroup `json:"conditions"`
	Priority      int                      `json:"priority"`
	Enabled       bool                     `json:"enabled"`
	DenialReason  string                   `json:"denial_reason"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`
}

// SupportTicket represents a false-positive appeal or support inquiry.
type SupportTicket struct {
	ID              uuid.UUID  `json:"id"`
	ReferenceCode   string     `json:"reference_code"`
	UserID          *uuid.UUID `json:"user_id,omitempty"`
	CampaignID      *uuid.UUID `json:"campaign_id,omitempty"`
	IncidentID      *uuid.UUID `json:"incident_id,omitempty"`
	RequesterEmail  string     `json:"requester_email"`
	RequesterName   string     `json:"requester_name"`
	Subject         string     `json:"subject"`
	Message         string     `json:"message"`
	RequestPath     string     `json:"request_path"`
	DenialReason    string     `json:"denial_reason"`
	MatchedRuleName string     `json:"matched_rule_name"`
	Status          string     `json:"status"`
	AdminNotes      string     `json:"admin_notes"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// SupportTicketInput validates incoming false-positive or customer support submissions.
type SupportTicketInput struct {
	Email           string `json:"email"`
	Name            string `json:"name"`
	Subject         string `json:"subject"`
	Message         string `json:"message"`
	IncidentID      string `json:"incident_id"`
	CampaignID      string `json:"campaign_id"`
	CampaignPublic  string `json:"campaign_public_id"`
	RequestPath     string `json:"request_path"`
	DenialReason    string `json:"denial_reason"`
	MatchedRuleName string `json:"matched_rule_name"`
}

// SecurityEventEntry is a privacy-safe traffic & denial record (no raw IPs).
type SecurityEventEntry struct {
	ID              int64     `json:"id"`
	IncidentID      uuid.UUID `json:"incident_id"`
	CampaignID      uuid.UUID `json:"campaign_id"`
	CampaignName    string    `json:"campaign_name,omitempty"`
	CampaignPublic  string    `json:"campaign_public_id,omitempty"`
	OccurredAt      time.Time `json:"occurred_at"`
	Kind            string    `json:"kind"`
	Country         string    `json:"country"`
	Device          string    `json:"device"`
	Browser         string    `json:"browser"`
	IPVersion       string    `json:"ip_version"`
	IsBot           bool      `json:"is_bot"`
	CrawlerProvider string    `json:"crawler_provider"`
	CrawlerVerified bool      `json:"crawler_verified"`
	IsProxy         bool      `json:"is_proxy"`
	IsEmptyUA       bool      `json:"is_empty_ua"`
	IsSuspiciousUA  bool      `json:"is_suspicious_ua"`
	RequestPath     string    `json:"request_path"`
	MatchedRuleID   *string   `json:"matched_rule_id,omitempty"`
	MatchedRuleName string    `json:"matched_rule_name"`
	DenialReason    string    `json:"denial_reason"`
	IPHash          string    `json:"ip_hash"`
}

// ListSuspiciousUARules lists configured suspicious user-agent detection rules.
func (s *Service) ListSuspiciousUARules(ctx context.Context) ([]SuspiciousUARuleRecord, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, pattern, match_type, case_sensitive, enabled, description, created_at, updated_at
		FROM suspicious_ua_rules
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SuspiciousUARuleRecord{}
	for rows.Next() {
		var r SuspiciousUARuleRecord
		if err := rows.Scan(&r.ID, &r.Name, &r.Pattern, &r.MatchType, &r.CaseSensitive, &r.Enabled, &r.Description, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SaveSuspiciousUARule validates and creates or updates a suspicious user-agent rule.
func (s *Service) SaveSuspiciousUARule(ctx context.Context, actor uuid.UUID, id *uuid.UUID, input SuspiciousUARuleRecord) (SuspiciousUARuleRecord, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Pattern = strings.TrimSpace(input.Pattern)
	input.MatchType = strings.ToLower(strings.TrimSpace(input.MatchType))
	input.Description = strings.TrimSpace(input.Description)
	if input.Name == "" || len(input.Name) > 120 {
		return SuspiciousUARuleRecord{}, fail(422, "invalid_rule", "Rule name must be between 1 and 120 characters")
	}
	if input.Pattern == "" || len(input.Pattern) > 512 {
		return SuspiciousUARuleRecord{}, fail(422, "invalid_pattern", "Pattern must be between 1 and 512 characters")
	}
	switch input.MatchType {
	case "contains", "prefix", "suffix", "exact", "regex":
	default:
		return SuspiciousUARuleRecord{}, fail(422, "invalid_match_type", "Match type must be contains, prefix, suffix, exact, or regex")
	}
	if input.MatchType == "regex" {
		tmp := classifier.SuspiciousUARule{Pattern: input.Pattern, MatchType: "regex", CaseSensitive: input.CaseSensitive}
		if err := classifier.CompileSuspiciousUARule(&tmp); err != nil {
			return SuspiciousUARuleRecord{}, fail(422, "invalid_regex", "Regex pattern is invalid: "+err.Error())
		}
	}

	var rec SuspiciousUARuleRecord
	var err error
	if id == nil {
		err = s.pool.QueryRow(ctx, `
			INSERT INTO suspicious_ua_rules (name, pattern, match_type, case_sensitive, enabled, description, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, name, pattern, match_type, case_sensitive, enabled, description, created_at, updated_at`,
			input.Name, input.Pattern, input.MatchType, input.CaseSensitive, input.Enabled, input.Description, actor).
			Scan(&rec.ID, &rec.Name, &rec.Pattern, &rec.MatchType, &rec.CaseSensitive, &rec.Enabled, &rec.Description, &rec.CreatedAt, &rec.UpdatedAt)
	} else {
		err = s.pool.QueryRow(ctx, `
			UPDATE suspicious_ua_rules
			SET name = $2, pattern = $3, match_type = $4, case_sensitive = $5, enabled = $6, description = $7, updated_at = now()
			WHERE id = $1
			RETURNING id, name, pattern, match_type, case_sensitive, enabled, description, created_at, updated_at`,
			*id, input.Name, input.Pattern, input.MatchType, input.CaseSensitive, input.Enabled, input.Description).
			Scan(&rec.ID, &rec.Name, &rec.Pattern, &rec.MatchType, &rec.CaseSensitive, &rec.Enabled, &rec.Description, &rec.CreatedAt, &rec.UpdatedAt)
	}
	if err != nil {
		return SuspiciousUARuleRecord{}, err
	}
	_ = s.audit(ctx, s.pool, &actor, "security.ua_rule.save", "suspicious_ua_rule", rec.ID.String(), "", map[string]any{"name": rec.Name, "enabled": rec.Enabled})
	return rec, nil
}

// DeleteSuspiciousUARule deletes a suspicious UA rule by ID.
func (s *Service) DeleteSuspiciousUARule(ctx context.Context, actor, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM suspicious_ua_rules WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fail(404, "not_found", "Suspicious user-agent rule not found")
	}
	return s.audit(ctx, s.pool, &actor, "security.ua_rule.delete", "suspicious_ua_rule", id.String(), "", nil)
}

func (s *Service) activeSuspiciousUARules(ctx context.Context) []classifier.SuspiciousUARule {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, name, pattern, match_type, case_sensitive, enabled, description
		FROM suspicious_ua_rules WHERE enabled = true ORDER BY created_at ASC`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []classifier.SuspiciousUARule
	for rows.Next() {
		var r classifier.SuspiciousUARule
		if rows.Scan(&r.ID, &r.Name, &r.Pattern, &r.MatchType, &r.CaseSensitive, &r.Enabled, &r.Description) == nil {
			_ = classifier.CompileSuspiciousUARule(&r)
			out = append(out, r)
		}
	}
	return out
}

func (s *Service) proxyPrefixes(ctx context.Context) []netip.Prefix {
	rows, err := s.pool.Query(ctx, `SELECT cidr::text FROM ip_proxy_ranges`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []netip.Prefix
	for rows.Next() {
		var raw string
		if rows.Scan(&raw) == nil {
			if p, err := netpolicy.ParseListEntry(raw); err == nil {
				out = append(out, p)
			}
		}
	}
	return out
}

// ListSecurityRules returns all global rules or rules scoped to a campaign.
func (s *Service) ListSecurityRules(ctx context.Context, campaignID *uuid.UUID) ([]SecurityRuleRecord, error) {
	query := `
		SELECT id, campaign_id, name, description, action, logic_operator, conditions, priority, enabled, denial_reason, created_at, updated_at
		FROM security_rules`
	var args []any
	if campaignID != nil {
		query += ` WHERE (campaign_id = $1 OR campaign_id IS NULL)`
		args = append(args, *campaignID)
	}
	query += ` ORDER BY priority ASC, created_at ASC`
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SecurityRuleRecord{}
	for rows.Next() {
		var r SecurityRuleRecord
		var rawCond []byte
		if err := rows.Scan(&r.ID, &r.CampaignID, &r.Name, &r.Description, &r.Action, &r.LogicOperator, &rawCond, &r.Priority, &r.Enabled, &r.DenialReason, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(rawCond, &r.Conditions)
		out = append(out, r)
	}
	return out, rows.Err()
}

// SaveSecurityRule validates and stores an AND/OR security policy rule.
func (s *Service) SaveSecurityRule(ctx context.Context, actor uuid.UUID, id *uuid.UUID, input SecurityRuleRecord) (SecurityRuleRecord, error) {
	if input.Priority == 0 {
		input.Priority = 100
	}
	domainRule := secpolicy.Rule{
		Name:          input.Name,
		Description:   strings.TrimSpace(input.Description),
		Action:        strings.ToLower(strings.TrimSpace(input.Action)),
		LogicOperator: strings.ToUpper(strings.TrimSpace(input.LogicOperator)),
		Conditions:    input.Conditions,
		Priority:      input.Priority,
		Enabled:       input.Enabled,
		DenialReason:  strings.TrimSpace(input.DenialReason),
	}
	if err := secpolicy.ValidateRule(&domainRule); err != nil {
		return SecurityRuleRecord{}, fail(422, "invalid_policy", err.Error())
	}
	if input.CampaignID != nil {
		var exists bool
		_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campaigns WHERE id = $1 AND status <> 'deleted')`, *input.CampaignID).Scan(&exists)
		if !exists {
			return SecurityRuleRecord{}, fail(404, "not_found", "Campaign not found")
		}
	}
	condRaw, err := json.Marshal(domainRule.Conditions)
	if err != nil {
		return SecurityRuleRecord{}, err
	}

	var rec SecurityRuleRecord
	var storedCond []byte
	if id == nil {
		err = s.pool.QueryRow(ctx, `
			INSERT INTO security_rules (campaign_id, name, description, action, logic_operator, conditions, priority, enabled, denial_reason, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id, campaign_id, name, description, action, logic_operator, conditions, priority, enabled, denial_reason, created_at, updated_at`,
			input.CampaignID, domainRule.Name, domainRule.Description, domainRule.Action, domainRule.LogicOperator, condRaw, domainRule.Priority, domainRule.Enabled, domainRule.DenialReason, actor).
			Scan(&rec.ID, &rec.CampaignID, &rec.Name, &rec.Description, &rec.Action, &rec.LogicOperator, &storedCond, &rec.Priority, &rec.Enabled, &rec.DenialReason, &rec.CreatedAt, &rec.UpdatedAt)
	} else {
		err = s.pool.QueryRow(ctx, `
			UPDATE security_rules
			SET campaign_id = $2, name = $3, description = $4, action = $5, logic_operator = $6, conditions = $7, priority = $8, enabled = $9, denial_reason = $10, updated_at = now()
			WHERE id = $1
			RETURNING id, campaign_id, name, description, action, logic_operator, conditions, priority, enabled, denial_reason, created_at, updated_at`,
			*id, input.CampaignID, domainRule.Name, domainRule.Description, domainRule.Action, domainRule.LogicOperator, condRaw, domainRule.Priority, domainRule.Enabled, domainRule.DenialReason).
			Scan(&rec.ID, &rec.CampaignID, &rec.Name, &rec.Description, &rec.Action, &rec.LogicOperator, &storedCond, &rec.Priority, &rec.Enabled, &rec.DenialReason, &rec.CreatedAt, &rec.UpdatedAt)
	}
	if err != nil {
		return SecurityRuleRecord{}, err
	}
	_ = json.Unmarshal(storedCond, &rec.Conditions)
	_ = s.audit(ctx, s.pool, &actor, "security.rule.save", "security_rule", rec.ID.String(), "", map[string]any{"name": rec.Name, "action": rec.Action, "enabled": rec.Enabled})
	return rec, nil
}

// DeleteSecurityRule removes a security rule. When ownerID is non-nil, enforces campaign ownership.
func (s *Service) DeleteSecurityRule(ctx context.Context, actor, id uuid.UUID, ownerID *uuid.UUID) error {
	var err error
	if ownerID != nil {
		tag, qErr := s.pool.Exec(ctx, `
			DELETE FROM security_rules sr
			USING campaigns c
			WHERE sr.id = $1 AND sr.campaign_id = c.id AND c.user_id = $2`, id, *ownerID)
		if qErr != nil {
			return qErr
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "not_found", "Security policy rule not found")
		}
	} else {
		tag, qErr := s.pool.Exec(ctx, `DELETE FROM security_rules WHERE id = $1`, id)
		if qErr != nil {
			return qErr
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "not_found", "Security policy rule not found")
		}
	}
	if err != nil {
		return err
	}
	return s.audit(ctx, s.pool, &actor, "security.rule.delete", "security_rule", id.String(), "", nil)
}

func (s *Service) activeSecurityRules(ctx context.Context, campaignID uuid.UUID) []secpolicy.Rule {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, campaign_id::text, name, description, action, logic_operator, conditions, priority, enabled, denial_reason
		FROM security_rules
		WHERE enabled = true AND (campaign_id IS NULL OR campaign_id = $1)
		ORDER BY priority ASC, (campaign_id IS NULL) ASC, created_at ASC`, campaignID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []secpolicy.Rule
	for rows.Next() {
		var r secpolicy.Rule
		var campID *string
		var rawCond []byte
		if rows.Scan(&r.ID, &campID, &r.Name, &r.Description, &r.Action, &r.LogicOperator, &rawCond, &r.Priority, &r.Enabled, &r.DenialReason) == nil {
			r.CampaignID = campID
			_ = json.Unmarshal(rawCond, &r.Conditions)
			out = append(out, r)
		}
	}
	return out
}

// SecurityEvents returns recent classified & access-denied traffic events (privacy-safe, no raw IP).
func (s *Service) SecurityEvents(ctx context.Context, campaignID *uuid.UUID, deniedOnly bool, page Page) ([]SecurityEventEntry, error) {
	page = normalizePage(page)
	query := `
		SELECT te.id, te.incident_id, te.campaign_id, c.name, c.public_id, te.occurred_at, te.kind,
		       te.country, te.device, te.browser, te.ip_version, te.is_bot, te.crawler_provider, te.crawler_verified,
		       te.is_proxy, te.is_empty_ua,
		       te.is_suspicious_ua, te.request_path, te.matched_rule_id::text, te.matched_rule_name,
		       te.denial_reason, te.ip_hash
		FROM traffic_events te
		JOIN campaigns c ON c.id = te.campaign_id
		WHERE ($1::uuid IS NULL OR te.campaign_id = $1)
		  AND ($2::boolean = false OR te.kind = 'blocked')
		ORDER BY te.occurred_at DESC
		LIMIT $3 OFFSET $4`
	rows, err := s.pool.Query(ctx, query, campaignID, deniedOnly, page.Limit, page.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SecurityEventEntry{}
	for rows.Next() {
		var e SecurityEventEntry
		if err := rows.Scan(
			&e.ID, &e.IncidentID, &e.CampaignID, &e.CampaignName, &e.CampaignPublic, &e.OccurredAt, &e.Kind,
			&e.Country, &e.Device, &e.Browser, &e.IPVersion, &e.IsBot, &e.CrawlerProvider, &e.CrawlerVerified,
			&e.IsProxy, &e.IsEmptyUA,
			&e.IsSuspiciousUA, &e.RequestPath, &e.MatchedRuleID, &e.MatchedRuleName,
			&e.DenialReason, &e.IPHash,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// CampaignSecurityEvents returns recent security events scoped to a customer-owned campaign.
func (s *Service) CampaignSecurityEvents(ctx context.Context, userID, campaignID uuid.UUID, deniedOnly bool, page Page) ([]SecurityEventEntry, error) {
	if _, err := s.GetCampaign(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	return s.SecurityEvents(ctx, &campaignID, deniedOnly, page)
}

// SubmitSupportTicket creates a transparent false-positive appeal or support ticket.
func (s *Service) SubmitSupportTicket(ctx context.Context, caller *User, input SupportTicketInput, ip, ua string) (SupportTicket, error) {
	ipH := s.ipHash(ip)
	if err := s.allow(ctx, "support_ticket:"+ipH, 10, time.Hour); err != nil {
		return SupportTicket{}, err
	}
	email := netpolicy.NormalizeEmail(input.Email)
	if caller != nil && email == "" {
		email = caller.Email
	}
	if err := netpolicy.ValidateEmail(email); err != nil {
		return SupportTicket{}, fail(422, "invalid_email", err.Error())
	}
	name := strings.TrimSpace(input.Name)
	if caller != nil && name == "" {
		name = caller.DisplayName
	}
	subject := strings.TrimSpace(input.Subject)
	if subject == "" {
		subject = "False-positive access restriction appeal"
	}
	if len(subject) > 160 {
		subject = subject[:160]
	}
	msg := strings.TrimSpace(input.Message)
	if len(msg) < 10 || len(msg) > 4000 {
		return SupportTicket{}, fail(422, "invalid_message", "Please provide between 10 and 4000 characters describing the issue")
	}

	var userID *uuid.UUID
	if caller != nil {
		id := caller.ID
		userID = &id
	}
	var campaignID *uuid.UUID
	var incidentUUID *uuid.UUID
	reqPath := strings.TrimSpace(input.RequestPath)
	denialReason := strings.TrimSpace(input.DenialReason)
	ruleName := strings.TrimSpace(input.MatchedRuleName)

	if id, err := uuid.Parse(strings.TrimSpace(input.IncidentID)); err == nil {
		incidentUUID = &id
		var evCamp uuid.UUID
		var evPath, evReason, evRule string
		if s.pool.QueryRow(ctx, `
			SELECT campaign_id, request_path, denial_reason, matched_rule_name
			FROM traffic_events WHERE incident_id = $1 LIMIT 1`, id).Scan(&evCamp, &evPath, &evReason, &evRule) == nil {
			campaignID = &evCamp
			if reqPath == "" {
				reqPath = evPath
			}
			if denialReason == "" {
				denialReason = evReason
			}
			if ruleName == "" {
				ruleName = evRule
			}
		}
	}
	if campaignID == nil && strings.TrimSpace(input.CampaignID) != "" {
		if cid, err := uuid.Parse(strings.TrimSpace(input.CampaignID)); err == nil {
			campaignID = &cid
		}
	}
	if campaignID == nil && strings.TrimSpace(input.CampaignPublic) != "" {
		var cid uuid.UUID
		if s.pool.QueryRow(ctx, `SELECT id FROM campaigns WHERE public_id = $1`, strings.TrimSpace(input.CampaignPublic)).Scan(&cid) == nil {
			campaignID = &cid
		}
	}

	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	refCode := "SUP-" + strings.ToUpper(hex.EncodeToString(buf))

	var t SupportTicket
	err := s.pool.QueryRow(ctx, `
		INSERT INTO support_tickets (
			reference_code, user_id, campaign_id, incident_id, requester_email, requester_name,
			subject, message, request_path, denial_reason, matched_rule_name, ip_hash, user_agent, status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, 'open')
		RETURNING id, reference_code, user_id, campaign_id, incident_id, requester_email, requester_name,
		          subject, message, request_path, denial_reason, matched_rule_name, status, admin_notes,
		          resolved_at, created_at, updated_at`,
		refCode, userID, campaignID, incidentUUID, email, trim(name, 100),
		subject, msg, trim(reqPath, 500), trim(denialReason, 300), trim(ruleName, 160), ipH, trim(ua, 300)).
		Scan(
			&t.ID, &t.ReferenceCode, &t.UserID, &t.CampaignID, &t.IncidentID, &t.RequesterEmail, &t.RequesterName,
			&t.Subject, &t.Message, &t.RequestPath, &t.DenialReason, &t.MatchedRuleName, &t.Status, &t.AdminNotes,
			&t.ResolvedAt, &t.CreatedAt, &t.UpdatedAt,
		)
	if err != nil {
		return SupportTicket{}, err
	}

	supportTo := s.settingString(ctx, "support_email", "support@example.com")
	_ = s.queueEmail(ctx, s.pool, supportTo, "[Support "+t.ReferenceCode+"] "+t.Subject,
		fmt.Sprintf("Ticket: %s\nFrom: %s <%s>\nIncident ID: %s\nPath: %s\nMatched Rule: %s\nDenial Reason: %s\n\n%s",
			t.ReferenceCode, t.RequesterName, t.RequesterEmail, uuidPtrStr(t.IncidentID), t.RequestPath, t.MatchedRuleName, t.DenialReason, t.Message))
	_ = s.audit(ctx, s.pool, userID, "support.ticket.create", "support_ticket", t.ID.String(), ipH, map[string]any{"reference": t.ReferenceCode})
	return t, nil
}

// ListCustomerSupportTickets returns support tickets submitted by the authenticated customer.
func (s *Service) ListCustomerSupportTickets(ctx context.Context, userID uuid.UUID) ([]SupportTicket, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, reference_code, user_id, campaign_id, incident_id, requester_email, requester_name,
		       subject, message, request_path, denial_reason, matched_rule_name, status, admin_notes,
		       resolved_at, created_at, updated_at
		FROM support_tickets
		WHERE user_id = $1
		ORDER BY created_at DESC LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSupportTickets(rows)
}

// AdminListSupportTickets lists false-positive appeals and customer support tickets for admins.
func (s *Service) AdminListSupportTickets(ctx context.Context, page Page) ([]SupportTicket, int, error) {
	page = normalizePage(page)
	where := `WHERE ($1 = '' OR reference_code ILIKE '%' || $1 || '%' OR requester_email ILIKE '%' || $1 || '%' OR subject ILIKE '%' || $1 || '%') AND ($2 = '' OR status = $2)`
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM support_tickets `+where, page.Query, page.Status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, reference_code, user_id, campaign_id, incident_id, requester_email, requester_name,
		       subject, message, request_path, denial_reason, matched_rule_name, status, admin_notes,
		       resolved_at, created_at, updated_at
		FROM support_tickets `+where+`
		ORDER BY created_at DESC LIMIT $3 OFFSET $4`, page.Query, page.Status, page.Limit, page.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items, err := scanSupportTickets(rows)
	return items, total, err
}

// AdminUpdateSupportTicket updates ticket status and administrator review notes.
func (s *Service) AdminUpdateSupportTicket(ctx context.Context, actor, id uuid.UUID, status, adminNotes string) (SupportTicket, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	switch status {
	case "open", "investigating", "resolved", "dismissed":
	default:
		return SupportTicket{}, fail(422, "invalid_status", "Status must be open, investigating, resolved, or dismissed")
	}
	var t SupportTicket
	err := s.pool.QueryRow(ctx, `
		UPDATE support_tickets
		SET status = $2, admin_notes = $3,
		    resolved_at = CASE WHEN $2 IN ('resolved', 'dismissed') THEN COALESCE(resolved_at, now()) ELSE NULL END,
		    updated_at = now()
		WHERE id = $1
		RETURNING id, reference_code, user_id, campaign_id, incident_id, requester_email, requester_name,
		          subject, message, request_path, denial_reason, matched_rule_name, status, admin_notes,
		          resolved_at, created_at, updated_at`,
		id, status, trim(strings.TrimSpace(adminNotes), 2000)).
		Scan(
			&t.ID, &t.ReferenceCode, &t.UserID, &t.CampaignID, &t.IncidentID, &t.RequesterEmail, &t.RequesterName,
			&t.Subject, &t.Message, &t.RequestPath, &t.DenialReason, &t.MatchedRuleName, &t.Status, &t.AdminNotes,
			&t.ResolvedAt, &t.CreatedAt, &t.UpdatedAt,
		)
	if err != nil {
		return SupportTicket{}, fail(404, "not_found", "Support ticket not found")
	}
	_ = s.audit(ctx, s.pool, &actor, "support.ticket.update", "support_ticket", t.ID.String(), "", map[string]any{"status": status, "reference": t.ReferenceCode})
	return t, nil
}

func scanSupportTickets(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]SupportTicket, error) {
	out := []SupportTicket{}
	for rows.Next() {
		var t SupportTicket
		if err := rows.Scan(
			&t.ID, &t.ReferenceCode, &t.UserID, &t.CampaignID, &t.IncidentID, &t.RequesterEmail, &t.RequesterName,
			&t.Subject, &t.Message, &t.RequestPath, &t.DenialReason, &t.MatchedRuleName, &t.Status, &t.AdminNotes,
			&t.ResolvedAt, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func buildSupportURL(appURL, incidentID, campaignPublicID, reason, ruleName, reqPath string) string {
	base := strings.TrimRight(appURL, "/") + "/access-denied"
	q := url.Values{}
	if incidentID != "" {
		q.Set("ref", incidentID)
	}
	if campaignPublicID != "" {
		q.Set("campaign", campaignPublicID)
	}
	if reason != "" {
		q.Set("reason", reason)
	}
	if ruleName != "" {
		q.Set("rule", ruleName)
	}
	if reqPath != "" {
		q.Set("path", reqPath)
	}
	if encoded := q.Encode(); encoded != "" {
		return base + "?" + encoded
	}
	return base
}

func uuidPtrStr(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}
