-- +goose Up
INSERT INTO plans (code, display_name, duration, duration_seconds, campaign_limit, price_micro, enabled, display_order)
VALUES
    ('daily_1', 'Daily · 1 campaign', 'daily', 86400, 1, 2000000, false, 10),
    ('daily_10', 'Daily · 10 campaigns', 'daily', 86400, 10, 8000000, false, 20),
    ('daily_50', 'Daily · 50 campaigns', 'daily', 86400, 50, 20000000, false, 30),
    ('daily_unlimited', 'Daily · Unlimited', 'daily', 86400, NULL, 40000000, false, 40),
    ('weekly_1', 'Weekly · 1 campaign', 'weekly', 604800, 1, 10000000, false, 50),
    ('weekly_10', 'Weekly · 10 campaigns', 'weekly', 604800, 10, 35000000, false, 60),
    ('weekly_50', 'Weekly · 50 campaigns', 'weekly', 604800, 50, 90000000, false, 70),
    ('weekly_unlimited', 'Weekly · Unlimited', 'weekly', 604800, NULL, 180000000, false, 80),
    ('monthly_1', 'Monthly · 1 campaign', 'monthly', 2592000, 1, 30000000, false, 90),
    ('monthly_10', 'Monthly · 10 campaigns', 'monthly', 2592000, 10, 100000000, false, 100),
    ('monthly_50', 'Monthly · 50 campaigns', 'monthly', 2592000, 50, 250000000, false, 110),
    ('monthly_unlimited', 'Monthly · Unlimited', 'monthly', 2592000, NULL, 500000000, false, 120);

INSERT INTO settings (key, value)
VALUES
    ('app_name', '"Ad Traffic Monitor"'),
    ('maintenance_mode', 'false'),
    ('retention_days', '30'),
    ('invoice_ttl_minutes', '60'),
    ('login_rate_limit', '10'),
    ('integration_rate_limit', '120'),
    ('support_email', '"support@example.com"');

-- +goose Down
DELETE FROM settings WHERE key IN (
    'app_name', 'maintenance_mode', 'retention_days', 'invoice_ttl_minutes',
    'login_rate_limit', 'integration_rate_limit', 'support_email'
);
DELETE FROM plans WHERE code IN (
    'daily_1', 'daily_10', 'daily_50', 'daily_unlimited',
    'weekly_1', 'weekly_10', 'weekly_50', 'weekly_unlimited',
    'monthly_1', 'monthly_10', 'monthly_50', 'monthly_unlimited'
);
