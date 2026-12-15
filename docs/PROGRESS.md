# Development Progress

## Project Status

Status: Ready for next enhancement pass (`installer/install.sh` interactive prompts + optional self-hosted Postfix SMTP `no-reply@domain`).

Current phase: Phase 12 — Installer Enhancement (Self-hosted SMTP + Interactive Setup)

Current task ID: P12-SMTP-INTERACTIVE

Latest verified Git checkpoint: `7ce681e` (pending new docs commit below)

## Completed Milestones (Commits)

- `6defa26` — Workspace preparation & ADR foundation
- `40bad9d` — Phase 1 Go backend foundation, Goose migrations, PHP fail-safe integration, React/Vite/Tailwind v4 scaffold
- `a0f3633` — Complete frontend (public, auth/2FA, customer dashboard, campaigns, subscriptions, USDT checkout, admin console, abuse prevention), Linux deployment configs/scripts, `API.md`, `SECURITY.md`, `PAYMENTS.md`, `DEPLOYMENT.md`, `COMPLETION_REPORT.md`
- `f15b539` — Production TRON TRC20 per-address scanner (`ScanTron`, `/v1/accounts/{address}/transactions/trc20`, `/wallet/gettransactioninfobyid`), Base58Check validation (`ValidateTronAddress`), `TestIntegrationScanTronAndWatchOnlyWallets`
- `e317f32` — `INSTALLATION.md`, turnkey `installer/install.sh`, registration rate limit, unused watch-only address recycling after 24h expiry, dynamic confirmation policy & wallet counts UI
- `6f822d5` — `.env.production.example` and ACME webroot SSL provisioning in `installer/install.sh`
- `7ce681e` — Boot auto-start for `postgresql`, `redis-server`, `nginx` (HTTP fallback + HTTPS), `atm-api`, `atm-worker`, and `certbot.timer`

## Exact Next Task (P12-SMTP-INTERACTIVE)

Enhance `installer/install.sh` and `INSTALLATION.md` so the operator never needs to manually edit server files after running `install.sh`:
1. **Interactive prompts** (when flags are omitted and stdin is a TTY, while keeping CLI flags for non-interactive runs):
   - Domain (`--domain`)
   - TLS / Let's Encrypt (`--enable-tls`)
   - Admin email, password, name (`--admin-email`, `--admin-password`, `--admin-name`)
   - SMTP choice: **Self-hosted Postfix** (`no-reply@<domain>`) OR **External SMTP relay** (prompt host/port/user/pass/from)
   - TronGrid API key (`--tron-api-key`) & optional watch-only `TREASURY_ADDRESS`
   - Optional initial watch-only deposit addresses import
   - Firewall (`--configure-firewall`)
2. **Self-hosted SMTP (`postfix`) support in `install.sh`**:
   - Note deliverability caveats (PTR/rDNS, SPF/DKIM/DMARC, port 25 outbound unblocked by VPS provider) in `INSTALLATION.md` and `install.sh` output.
   - Install and configure `postfix` (`myhostname`, `mydomain`, `inet_interfaces = loopback-only`, `SMTP_HOST=127.0.0.1`, `SMTP_PORT=25`, `SMTP_FROM=no-reply@<domain>`, empty username/password — check `backend/internal/app/auth.go` `deliverEmail` works with `127.0.0.1:25` and empty `SMTPUsername`!).
   - Verify `postfix.service` enabled on boot alongside `postgresql`, `redis-server`, `nginx`, `atm-api`, `atm-worker`.
3. **Environment generation**:
   - Auto-generate random `DB_PASS`, `SESSION_SECRET`, `ENCRYPTION_KEY`.
   - Write `/etc/ad-traffic-monitor/env` (and symlink/copy or keep `$APP_DIR/.env` consistent if needed) with `DATABASE_URL`, `REDIS_URL`, `SMTP_*`, `TRON_API_KEY`, `APP_URL`, `CORS_ORIGINS`, `APP_ENV=production`.
4. **Verify**: `bash -n installer/install.sh`, `go test ./...`, `npm run build`, update docs, and commit.

## Local Development State

- Local `.env` currently has `APP_ENV=production` placeholders (user edited line 3); for local dev testing run `cp .env.example .env`.
- Docker containers (`postgres`, `redis`, `mailpit`) and Vite (`5173`) were running; `cmd/api` and `cmd/worker` need `APP_ENV=development` (`.env.example`) to run locally.
