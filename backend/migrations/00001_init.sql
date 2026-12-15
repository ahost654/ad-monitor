-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL,
    password_hash text NOT NULL,
    display_name text NOT NULL DEFAULT '',
    role text NOT NULL CHECK (role IN ('customer', 'administrator')),
    status text NOT NULL CHECK (status IN ('pending', 'active', 'suspended')),
    email_verified_at timestamptz,
    totp_enabled boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_lower_idx ON users (lower(email));

CREATE TABLE user_security_settings (
    user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    totp_secret_encrypted text,
    totp_pending_encrypted text,
    recovery_code_hashes text[] NOT NULL DEFAULT '{}',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    csrf_hash text NOT NULL,
    user_agent text NOT NULL DEFAULT '',
    ip_hash text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    absolute_expires_at timestamptz NOT NULL,
    revoked_at timestamptz
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

CREATE TABLE email_verification_tokens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE password_reset_tokens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE plans (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text NOT NULL UNIQUE,
    display_name text NOT NULL,
    duration text NOT NULL CHECK (duration IN ('daily', 'weekly', 'monthly')),
    duration_seconds integer NOT NULL CHECK (duration_seconds > 0),
    campaign_limit integer CHECK (campaign_limit IS NULL OR campaign_limit > 0),
    price_micro bigint NOT NULL CHECK (price_micro >= 0),
    enabled boolean NOT NULL DEFAULT false,
    display_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE subscriptions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    plan_id uuid REFERENCES plans (id),
    status text NOT NULL CHECK (status IN ('pending', 'active', 'expired', 'cancelled', 'suspended')),
    campaign_limit integer CHECK (campaign_limit IS NULL OR campaign_limit > 0),
    duration_seconds integer NOT NULL,
    price_micro bigint NOT NULL,
    plan_name text NOT NULL,
    starts_at timestamptz,
    expires_at timestamptz,
    pending_plan_id uuid REFERENCES plans (id),
    pending_plan_name text,
    pending_campaign_limit integer,
    pending_duration_seconds integer,
    pending_price_micro bigint,
    pending_starts_at timestamptz,
    source text NOT NULL CHECK (source IN ('payment', 'admin')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX subscriptions_one_active_idx ON subscriptions (user_id) WHERE status = 'active';
CREATE INDEX subscriptions_user_idx ON subscriptions (user_id, created_at DESC);

CREATE TABLE campaigns (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    public_id text NOT NULL UNIQUE,
    name text NOT NULL,
    website_url text NOT NULL,
    destination_url text NOT NULL,
    status text NOT NULL CHECK (status IN ('active', 'paused', 'expired', 'suspended', 'deleted')),
    suspended_by_admin boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE INDEX campaigns_owner_idx ON campaigns (user_id, status);

CREATE TABLE campaign_credentials (
    campaign_id uuid PRIMARY KEY REFERENCES campaigns (id) ON DELETE CASCADE,
    key_id text NOT NULL UNIQUE,
    secret_encrypted text NOT NULL,
    secret_hint text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    rotated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE traffic_events (
    id bigserial PRIMARY KEY,
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    kind text NOT NULL CHECK (kind IN ('visit', 'destination', 'blocked')),
    country text NOT NULL DEFAULT '',
    device text NOT NULL DEFAULT '',
    browser text NOT NULL DEFAULT '',
    ip_hash text NOT NULL DEFAULT '',
    aggregated boolean NOT NULL DEFAULT false
);
CREATE INDEX traffic_events_campaign_idx ON traffic_events (campaign_id, occurred_at DESC);
CREATE INDEX traffic_events_unaggregated_idx ON traffic_events (id) WHERE aggregated = false;

CREATE TABLE campaign_hourly_stats (
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    bucket timestamptz NOT NULL,
    visits bigint NOT NULL DEFAULT 0,
    destination_visits bigint NOT NULL DEFAULT 0,
    blocked bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (campaign_id, bucket)
);

CREATE TABLE campaign_daily_stats (
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    bucket date NOT NULL,
    visits bigint NOT NULL DEFAULT 0,
    destination_visits bigint NOT NULL DEFAULT 0,
    blocked bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (campaign_id, bucket)
);

CREATE TABLE campaign_dimension_daily (
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    bucket date NOT NULL,
    dimension text NOT NULL CHECK (dimension IN ('country', 'device', 'browser')),
    value text NOT NULL,
    visits bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (campaign_id, bucket, dimension, value)
);

CREATE TABLE wallet_addresses (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    network text NOT NULL,
    address text NOT NULL UNIQUE,
    derivation_index integer NOT NULL,
    status text NOT NULL CHECK (status IN ('available', 'assigned', 'retired')),
    assigned_invoice_id uuid,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX wallet_addresses_available_idx ON wallet_addresses (network, derivation_index) WHERE status = 'available';

CREATE TABLE payment_invoices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    plan_id uuid REFERENCES plans (id),
    status text NOT NULL CHECK (status IN (
        'pending', 'detected', 'confirming', 'confirmed', 'underpaid', 'overpaid',
        'expired', 'failed', 'manual_review', 'cancelled'
    )),
    amount_micro bigint NOT NULL CHECK (amount_micro > 0),
    received_micro bigint NOT NULL DEFAULT 0 CHECK (received_micro >= 0),
    network text NOT NULL,
    token_contract text NOT NULL,
    deposit_address text NOT NULL,
    expires_at timestamptz NOT NULL,
    plan_snapshot jsonb NOT NULL,
    confirmed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX payment_invoices_user_idx ON payment_invoices (user_id, created_at DESC);
CREATE INDEX payment_invoices_address_idx ON payment_invoices (network, deposit_address);

ALTER TABLE wallet_addresses
    ADD CONSTRAINT wallet_addresses_invoice_fk
    FOREIGN KEY (assigned_invoice_id) REFERENCES payment_invoices (id);

CREATE TABLE blockchain_transactions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    network text NOT NULL,
    tx_id text NOT NULL,
    event_index integer NOT NULL DEFAULT 0,
    token_contract text NOT NULL,
    to_address text NOT NULL,
    amount_micro bigint NOT NULL,
    success boolean NOT NULL,
    confirmations integer NOT NULL DEFAULT 0,
    block_number bigint NOT NULL DEFAULT 0,
    block_time timestamptz NOT NULL,
    removed boolean NOT NULL DEFAULT false,
    invoice_id uuid REFERENCES payment_invoices (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (network, tx_id, event_index)
);
CREATE INDEX blockchain_transactions_invoice_idx ON blockchain_transactions (invoice_id);

CREATE TABLE payment_allocations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id uuid NOT NULL REFERENCES payment_invoices (id) ON DELETE CASCADE,
    transaction_id uuid NOT NULL REFERENCES blockchain_transactions (id),
    amount_micro bigint NOT NULL CHECK (amount_micro > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (invoice_id, transaction_id)
);

CREATE TABLE blockchain_scan_checkpoints (
    network text PRIMARY KEY,
    checkpoint text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE mock_chain_transfers (
    id bigserial PRIMARY KEY,
    network text NOT NULL,
    tx_id text NOT NULL,
    event_index integer NOT NULL DEFAULT 0,
    token_contract text NOT NULL,
    to_address text NOT NULL,
    amount_micro bigint NOT NULL,
    success boolean NOT NULL,
    confirmations integer NOT NULL,
    block_number bigint NOT NULL DEFAULT 0,
    block_time timestamptz NOT NULL DEFAULT now(),
    removed boolean NOT NULL DEFAULT false,
    UNIQUE (network, tx_id, event_index)
);

CREATE TABLE ip_blocklist (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    cidr cidr NOT NULL UNIQUE,
    note text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE ip_allowlist (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    cidr cidr NOT NULL UNIQUE,
    note text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE list_imports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    list_type text NOT NULL CHECK (list_type IN ('block', 'allow')),
    actor_id uuid REFERENCES users (id),
    inserted_count integer NOT NULL,
    duplicate_count integer NOT NULL,
    invalid_count integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE settings (
    key text PRIMARY KEY,
    value jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE announcements (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text NOT NULL,
    body text NOT NULL,
    audience text NOT NULL CHECK (audience IN ('all', 'customers', 'administrators')),
    published boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_logs (
    id bigserial PRIMARY KEY,
    actor_id uuid REFERENCES users (id),
    action text NOT NULL,
    target_type text NOT NULL DEFAULT '',
    target_id text NOT NULL DEFAULT '',
    metadata jsonb NOT NULL DEFAULT '{}',
    ip_hash text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_created_idx ON audit_logs (created_at DESC);

CREATE TABLE background_jobs (
    name text PRIMARY KEY,
    last_started_at timestamptz,
    last_finished_at timestamptz,
    last_success_at timestamptz,
    last_error text NOT NULL DEFAULT ''
);

CREATE TABLE outbox_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    topic text NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz
);

CREATE TABLE email_outbox (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    to_email text NOT NULL,
    subject text NOT NULL,
    body_text text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    sent_at timestamptz,
    last_error text NOT NULL DEFAULT ''
);

-- +goose Down
DROP TABLE IF EXISTS email_outbox;
DROP TABLE IF EXISTS outbox_events;
DROP TABLE IF EXISTS background_jobs;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS announcements;
DROP TABLE IF EXISTS settings;
DROP TABLE IF EXISTS list_imports;
DROP TABLE IF EXISTS ip_allowlist;
DROP TABLE IF EXISTS ip_blocklist;
DROP TABLE IF EXISTS mock_chain_transfers;
DROP TABLE IF EXISTS blockchain_scan_checkpoints;
DROP TABLE IF EXISTS payment_allocations;
DROP TABLE IF EXISTS blockchain_transactions;
ALTER TABLE wallet_addresses DROP CONSTRAINT IF EXISTS wallet_addresses_invoice_fk;
DROP TABLE IF EXISTS payment_invoices;
DROP TABLE IF EXISTS wallet_addresses;
DROP TABLE IF EXISTS campaign_dimension_daily;
DROP TABLE IF EXISTS campaign_daily_stats;
DROP TABLE IF EXISTS campaign_hourly_stats;
DROP TABLE IF EXISTS traffic_events;
DROP TABLE IF EXISTS campaign_credentials;
DROP TABLE IF EXISTS campaigns;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS plans;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS email_verification_tokens;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS user_security_settings;
DROP TABLE IF EXISTS users;
