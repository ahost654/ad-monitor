-- +goose Up
ALTER TABLE traffic_events
    ADD COLUMN IF NOT EXISTS incident_id uuid NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN IF NOT EXISTS ip_version text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS is_bot boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS is_proxy boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS is_empty_ua boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS is_suspicious_ua boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS request_path text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS matched_rule_id uuid,
    ADD COLUMN IF NOT EXISTS matched_rule_name text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS denial_reason text NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS traffic_events_incident_idx ON traffic_events (incident_id);
CREATE INDEX IF NOT EXISTS traffic_events_kind_idx ON traffic_events (campaign_id, kind, occurred_at DESC);

ALTER TABLE campaign_dimension_daily
    DROP CONSTRAINT IF EXISTS campaign_dimension_daily_dimension_check;
ALTER TABLE campaign_dimension_daily
    ADD CONSTRAINT campaign_dimension_daily_dimension_check
    CHECK (dimension IN ('country', 'device', 'browser', 'ip_version'));

ALTER TABLE list_imports
    DROP CONSTRAINT IF EXISTS list_imports_list_type_check;
ALTER TABLE list_imports
    ADD CONSTRAINT list_imports_list_type_check
    CHECK (list_type IN ('block', 'allow', 'proxy'));

CREATE TABLE IF NOT EXISTS ip_proxy_ranges (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    cidr cidr NOT NULL UNIQUE,
    note text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS suspicious_ua_rules (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    pattern text NOT NULL,
    match_type text NOT NULL CHECK (match_type IN ('contains', 'prefix', 'suffix', 'exact', 'regex')),
    case_sensitive boolean NOT NULL DEFAULT false,
    enabled boolean NOT NULL DEFAULT true,
    description text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS security_rules (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid REFERENCES campaigns (id) ON DELETE CASCADE,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    action text NOT NULL CHECK (action IN ('allow', 'deny')),
    logic_operator text NOT NULL CHECK (logic_operator IN ('AND', 'OR')),
    conditions jsonb NOT NULL,
    priority integer NOT NULL DEFAULT 100,
    enabled boolean NOT NULL DEFAULT true,
    denial_reason text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS security_rules_active_idx ON security_rules (enabled, priority, created_at);

CREATE TABLE IF NOT EXISTS support_tickets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    reference_code text NOT NULL UNIQUE,
    user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    campaign_id uuid REFERENCES campaigns (id) ON DELETE SET NULL,
    incident_id uuid,
    requester_email text NOT NULL,
    requester_name text NOT NULL DEFAULT '',
    subject text NOT NULL,
    message text NOT NULL,
    request_path text NOT NULL DEFAULT '',
    denial_reason text NOT NULL DEFAULT '',
    matched_rule_name text NOT NULL DEFAULT '',
    ip_hash text NOT NULL DEFAULT '',
    user_agent text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'investigating', 'resolved', 'dismissed')),
    admin_notes text NOT NULL DEFAULT '',
    resolved_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS support_tickets_status_idx ON support_tickets (status, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS support_tickets;
DROP TABLE IF EXISTS security_rules;
DROP TABLE IF EXISTS suspicious_ua_rules;
DROP TABLE IF EXISTS ip_proxy_ranges;

ALTER TABLE list_imports
    DROP CONSTRAINT IF EXISTS list_imports_list_type_check;
ALTER TABLE list_imports
    ADD CONSTRAINT list_imports_list_type_check
    CHECK (list_type IN ('block', 'allow'));

ALTER TABLE campaign_dimension_daily
    DROP CONSTRAINT IF EXISTS campaign_dimension_daily_dimension_check;
ALTER TABLE campaign_dimension_daily
    ADD CONSTRAINT campaign_dimension_daily_dimension_check
    CHECK (dimension IN ('country', 'device', 'browser'));

DROP INDEX IF EXISTS traffic_events_kind_idx;
DROP INDEX IF EXISTS traffic_events_incident_idx;
ALTER TABLE traffic_events
    DROP COLUMN IF EXISTS denial_reason,
    DROP COLUMN IF EXISTS matched_rule_name,
    DROP COLUMN IF EXISTS matched_rule_id,
    DROP COLUMN IF EXISTS request_path,
    DROP COLUMN IF EXISTS is_suspicious_ua,
    DROP COLUMN IF EXISTS is_empty_ua,
    DROP COLUMN IF EXISTS is_proxy,
    DROP COLUMN IF EXISTS is_bot,
    DROP COLUMN IF EXISTS ip_version,
    DROP COLUMN IF EXISTS incident_id;
