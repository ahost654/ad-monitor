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
- Destination routing is transparent and uniform across all permitted visitors. Default global bot protection (`bot_protection_enabled`, enabled by migration `00004_global_bot_protection.sql` across all existing and future campaigns) blocks detected bots with HTTP `403`, exempting genuine Google and Facebook crawlers only after verifying IP ownership (`internal/crawlers` against official Google crawler CIDRs, Meta AS32934 CIDRs, and optional FCrDNS) — never User-Agent strings alone. Verified crawlers still pass all remaining IP blocklist, security-policy, rate-limit, and subscription checks.
- Migration `00005_default_security_policies.sql` seeds 8 disabled (`enabled = false`), editable global policy templates in `Admin → Security & Bots` (`Unsupported Device`, `India Service Availability`, `Missing User-Agent`, `Suspicious User-Agent`, `Proxy Restriction`, `Suspicious Proxy Request`, `Unidentified Proxy Request`, `Suspicious Client`) using exact classifier device categories without duplicating global bot protection. Device and geographic restrictions stay disabled until enabled by an operator where service compatibility or regional availability requires them.
- Visitor IP extraction honors forwarding headers (`X-Forwarded-For` right-to-left, `CF-Connecting-IP`, `True-Client-IP`, `X-Real-IP`, `Forwarded`) **only** when the direct peer IP matches configured trusted proxy CIDRs (`atm_detect_visitor_ip()` in PHP and `netpolicy.ResolveClientIP` in Go, replacing unconditional `chi/middleware.RealIP`), preventing `X-Forwarded-For` spoofing.
- IP allowlists, blocklists, proxy detection, bot protection, suspicious user-agent rules, AND/OR security policies, and rate limits serve solely as security/abuse controls.
- Restricted visitors receive an explicit HTTP `403 Forbidden` access-denied response showing the denial reason, matched security rule, Incident Reference ID, and an appeal link to submit a false-positive support ticket (`/access-denied`).
- Security policies evaluate consistently on direct requests to protected subdirectories using canonicalized paths (`path.Clean` after decoding traversal sequences) and `auto_prepend_file` integration guidance.
- IPv4 and IPv6 addresses are normalized cleanly (IPv4-mapped IPv6 unmapped) for CIDR, GeoIP, and policy matching; IPv6 alone is never treated as malicious.

## Secrets, Privacy & Headers

- Raw visitor IP addresses are not stored in `traffic_events` or `support_tickets`; only a daily salted HMAC-SHA256 digest (`DailyIPHash`) is stored.
- Country detection resolves locally inside the Go backend (`internal/geoip`) using an embedded RIR CIDR database (`data/geoip.csv.gz`) or operator-provided local `.mmdb`/`.csv` database (`GEOIP_DB_PATH`) with zero external GeoIP API calls.
- Strict CORS origin allowlist (`CORS_ORIGINS`), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, and `Cache-Control: no-store` on API responses.
- Production startup refuses to boot with `PAYMENT_PROVIDER=mock`, `WALLET_PROVIDER=mock`, `http://` `APP_URL`, default development secrets, or missing `SMTP_HOST` / `TRON_API_KEY`.
