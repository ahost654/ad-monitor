-- +goose Up
ALTER TABLE traffic_events
    ADD COLUMN IF NOT EXISTS crawler_provider text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS crawler_verified boolean NOT NULL DEFAULT false;

INSERT INTO settings (key, value)
VALUES ('bot_protection_enabled', 'true')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
DELETE FROM settings WHERE key = 'bot_protection_enabled';
ALTER TABLE traffic_events
    DROP COLUMN IF EXISTS crawler_verified,
    DROP COLUMN IF EXISTS crawler_provider;
