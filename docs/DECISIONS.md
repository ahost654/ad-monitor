# Architectural Decisions

## ADR-001 — Cookie sessions

Status: Accepted

The API uses HttpOnly session cookies plus a readable CSRF cookie. The browser never stores access tokens in localStorage. Integration calls from customer websites use HMAC request signatures and do not use the session cookie.

SameSite=Lax is the default. The Secure flag is required when `APP_ENV=production`.

## ADR-002 — Monetary units

Status: Accepted

USDT amounts are stored as integers in micro-units (6 decimal places). One USDT is 1,000,000 units. Floating-point arithmetic is not used for balances, invoices, or allocations.

## ADR-003 — Unlimited campaign capacity

Status: Accepted

`plans.campaign_limit` and the subscription snapshot are NULL when the plan is unlimited. Enforcement treats NULL as no numeric cap. A numeric limit is never substituted for unlimited.

## ADR-004 — Plan changes

Status: Accepted

Invoice rows store an immutable snapshot of plan name, duration, campaign limit, and price.

- Purchasing the same campaign limit extends `expires_at` by the purchased duration from the later of now and the current expiration.
- A higher campaign limit, including a move to unlimited, applies immediately. Expiration extends the same way. The current limit is never lowered as a side effect.
- A lower campaign limit is queued. Current entitlements stay in place until `expires_at`. The purchased duration starts at that timestamp.
- Disabling a plan blocks new checkout. Existing subscriptions continue until they expire.
- Renewal does not clear an administrator suspension on a campaign.
- Expired subscriptions keep campaign rows and disable subscription-dependent routing and creation. A later activation restores campaigns that are not paused, deleted, or suspended.

## ADR-005 — Payment providers

Status: Accepted

`BlockchainProvider` is the network boundary. Development and automated tests use the deterministic mock provider. The process refuses to start when `APP_ENV=production` and `PAYMENT_PROVIDER=mock`.

The mock provider does not generate real private keys. Automatic treasury sweeps stay disabled.

The only token contract accepted for TRON is the configured official USDT contract. The default is `TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t`. Customers cannot supply a contract address.

## ADR-006 — Database access

Status: Accepted

PostgreSQL is accessed with pgx connection pools and parameterized SQL inside domain repositories. Goose owns schema migrations. sqlc remains compatible with this layout, but queries are maintained beside the repositories so the service can be built and tested without a generated query package.

## ADR-007 — Credential storage

Status: Accepted

Campaign integration secrets and TOTP secrets are encrypted with AES-GCM before they are stored. The encryption key comes from `ENCRYPTION_KEY`. Secrets are not written to logs. Installation instructions for the owning customer are the only customer path that returns the current integration secret.

## ADR-008 — Traffic privacy

Status: Accepted

Raw IP addresses are not stored. Events keep a daily hash, a coarse country code when the integration supplies one, and a coarse device and browser family parsed from the user agent. Dashboard queries read hourly, daily, and dimension aggregates.

## ADR-009 — Routing transparency

Status: Accepted

The PHP integration asks the API whether the campaign is eligible. When it is eligible, the visitor is redirected to the configured destination for every client. Eligibility does not depend on user-agent lists, advertising-review detection, or cloaking. When the campaign, subscription, or API is unavailable, the customer's original page continues to render.

IP blocklists, allowlists, and rate limits are security controls. They are not used to hide destinations from reviewers.

## ADR-010 — Visual design priority

Status: Accepted

DESIGN.md overrides generic design-skill output. A skill search suggested glassmorphism, a blue and orange palette, and Plus Jakarta Sans. Those conflict with DESIGN.md, which requires the documented indigo tokens, Geist or Inter, subtle borders, and no glassmorphism. The interface follows DESIGN.md.

## ADR-011 — Email delivery

Status: Accepted

Transactional email is written to `email_outbox` and then sent through SMTP. Local Docker Compose runs Mailpit. Tests can read the outbox when SMTP is unavailable. Verification and reset links are not logged.

## ADR-012 — Per-address TronGrid TRC20 monitoring and Base58Check validation

Status: Accepted

Global contract event polling (`/v1/contracts/{usdt}/events?limit=100`) cannot keep up with mainnet TRC20 USDT transfer volume without risking missed deposits. `ScanTron` instead queries `/v1/accounts/{deposit_address}/transactions/trc20` per open invoice (with pagination), verifies `token_info.address`, `decimals == 6`, and `type == Transfer`, and cross-checks `/wallet/gettransactioninfobyid` (`receipt.result == SUCCESS`) against `/wallet/getnowblock` for exact confirmation counts. All configured and imported TRON addresses undergo Base58Check (`0x41` + double-SHA256 checksum) validation.

## ADR-013 — Self-hosted SMTP option in installer

Status: Accepted

`installer/install.sh` supports interactive prompting for all configuration values (domain, TLS, admin bootstrap, SMTP mode, TronGrid key, optional treasury address, optional watch-only TRON addresses, and UFW firewall) plus an optional local Postfix + OpenDKIM send-only setup (`inet_interfaces = loopback-only`, `SMTP_HOST=127.0.0.1`, `SMTP_PORT=25`, `SMTP_FROM=no-reply@<domain>`, 2048-bit `atm._domainkey.<domain>` DKIM signing). Operators choosing self-hosted SMTP require unblocked outbound TCP/25 on their VPS plus DNS A, SPF, DKIM, DMARC, and PTR/rDNS records printed at the end of `install.sh`; otherwise an external SMTP relay is supported on port 587/465.

## ADR-014 — Local GeoIP, 10-device classification, and transparent AND/OR access control

Status: Accepted

1. **Local GeoIP (`internal/geoip`)**: Country detection runs strictly in-process with zero runtime external network calls using an embedded collapsed RIR CIDR database (`data/geoip.csv.gz`) or an optional local `.mmdb`/`.csv` database configured via `GEOIP_DB_PATH`.
2. **Orthogonal device and bot/proxy signals**: `netpolicy.ClassifyUserAgent` assigns every request to one of the 10 device types (`desktop`, `mobile`, `tablet`, `console`, `tv`, `car browser`, `smart display`, `camera`, `portable media player`, `unknown`), independent of generic bot detection, proxy header/CIDR detection, empty UA detection, and suspicious UA rule matching.
3. **IPv6 neutrality & IPv4-mapped normalization**: `classifier.ClassifyIP` unmaps IPv4-mapped IPv6 addresses (`::ffff:x.x.x.x`) and treats IPv6 identically to IPv4 unless matched by an explicit configured rule or CIDR range.
4. **Transparent 403 denial & false-positive appeals**: Security policy denials (`secpolicy`) return `access_denied: true` with matched rule/reason, incident UUID, and false-positive appeal link while leaving the 3-line PHP integration snippet unchanged and never substituting deceptive reviewer content.

## ADR-015 — Default global bot protection, IP-verified Google/Facebook exemptions, and trusted-proxy IP resolution

Status: Accepted

1. **Global bot protection enabled by default**: Migration `00004_global_bot_protection.sql` seeds `bot_protection_enabled = true`, enforcing HTTP `403` denial for detected bots across all existing and future campaigns (`reason = "bot_blocked"`, `matched_rule_name = "Global Bot Protection"`).
2. **Verified crawler IP ownership only**: `internal/crawlers` verifies Google crawlers strictly against Google's published `common-crawlers.json` + `special-crawlers.json` CIDR allocations (plus optional FCrDNS `*.googlebot.com` / `*.google.com`) and Facebook/Meta crawlers against Meta AS32934 announced prefixes (plus optional FCrDNS `*.fbsv.net` / `*.tfbnw.net` / `*.facebook.com`). Cross-provider spoofing (Google UA on Meta IP or vice versa) and User-Agent-only spoofing are rejected.
3. **Remaining checks & consistent content**: Exempted crawlers bypass only the default bot block; they still evaluate IP blocklists, campaign/subscription eligibility, and all active `security_rules`. Every permitted visitor (human or verified crawler) receives the identical destination or fallback response.
4. **Anti-spoofing IP resolution**: `chi/middleware.RealIP` is removed from `httpapi` in favor of `netpolicy.ResolveClientIP`, and `atm-monitor.php` resolves `visitor_ip` right-to-left only when `REMOTE_ADDR` is a trusted proxy, passing the HMAC-signed `visitor_ip` in the integration payload.

## ADR-016 — Seeded disabled global security policy templates

Status: Accepted

Migration `00005_default_security_policies.sql` seeds 8 global (`campaign_id IS NULL`), disabled (`enabled = false`), editable policy templates with fixed deterministic UUIDs (`00000000-0000-4000-8000-000000000101` through `...0108`) using `ON CONFLICT (id) DO NOTHING`:
- `Unsupported Device` (`device NOT IN mobile, tablet`, AND, priority `100`)
- `India Service Availability` (`country NEQ IN`, AND, priority `110`)
- `Missing User-Agent` (`is_empty_ua EQ true`, AND, priority `120`)
- `Suspicious User-Agent` (`is_suspicious_ua EQ true`, AND, priority `130`)
- `Proxy Restriction` (`is_proxy EQ true`, AND, priority `140`)
- `Suspicious Proxy Request` (`is_proxy EQ true; is_suspicious_ua EQ true`, AND, priority `150`)
- `Unidentified Proxy Request` (`is_proxy EQ true; is_empty_ua EQ true`, AND, priority `160`)
- `Suspicious Client` (`is_suspicious_ua EQ true; is_empty_ua EQ true`, OR, priority `170`)

Leaving all 8 disabled preserves existing customer campaigns and bot-protection defaults (`00004_global_bot_protection.sql`) without duplicating bot rules or blocking IPv6-only traffic. Administrators can inspect, edit, toggle, or delete each template in `Admin → Security & Bots`.
