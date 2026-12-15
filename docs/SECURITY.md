# Security Architecture and Controls

## Authentication & Sessions

- Passwords are hashed using Argon2id (`m=65536, t=2, p=2`) via `internal/secret`. Minimum 12 characters with mixed letters and digits.
- Sessions use 256-bit cryptographic tokens stored only as SHA-256 hashes in PostgreSQL (`sessions.token_hash`).
- Session cookies (`atm_session`) are `HttpOnly`, `SameSite=Lax`, and `Secure` when `APP_ENV=production`.
- Mutating API requests require the `X-CSRF-Token` header matching the per-session CSRF hash (`atm_csrf`).
- Sliding expiration extends up to 24 hours within a 7-day absolute lifetime. Password resets, account suspension, and administrator session revocation invalidate all active sessions immediately.
- TOTP secrets are encrypted with AES-256-GCM (`ENCRYPTION_KEY`) before storage. Administrators are required to have TOTP enabled when `APP_ENV=production`.

## Multi-Tenancy & Authorization

- All customer queries scope strictly by authenticated `user_id` derived from the server session—never from client-supplied IDs.
- Administrators are checked on every `/api/v1/admin/*` route via `requireAdmin`.
- Campaign creation locks the user and active subscription rows (`SELECT ... FOR UPDATE`) inside a PostgreSQL transaction to prevent concurrent quota bypasses.

## Integration & URL Security

- Integration endpoints authenticate via per-campaign `key_id` and AES-GCM encrypted HMAC-SHA256 signing secrets with a 300-second replay timestamp window.
- Public URLs (`website_url`, `destination_url`) are restricted to `http`/`https`, strip userinfo credentials, and reject loopback, private, link-local, `.localhost`, `.local`, and `.internal` hosts. The backend never fetches arbitrary customer URLs.
- Destination routing is transparent and uniform across all visitor user agents. IP allowlists, blocklists, and rate limits serve solely as security/abuse controls.

## Secrets, Privacy & Headers

- Raw visitor IP addresses are not stored in `traffic_events`; only a daily HMAC-SHA256 digest (`DailyIPHash`) is stored.
- Strict CORS origin allowlist (`CORS_ORIGINS`), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, and `Cache-Control: no-store` on API responses.
- Production startup refuses to boot with `PAYMENT_PROVIDER=mock`, `WALLET_PROVIDER=mock`, `http://` `APP_URL`, default development secrets, or missing `SMTP_HOST` / `TRON_API_KEY`.
