# Development Progress

## Project Status

Status: **Development Complete (`P12-SMTP-INTERACTIVE` completed & verified)**. Ready for fresh Ubuntu 24.04 LTS production deployment using `installer/install.sh`.

Current phase: Phase 12 — Production Turnkey Installer & Verification (Complete)

Current task ID: P12-SMTP-INTERACTIVE (Done)

Latest verified Git checkpoint: pending commit below (`21a3215` parent)

## Completed Milestones (Commits)

- `6defa26` — Workspace preparation & ADR foundation
- `40bad9d` — Phase 1 Go backend foundation, Goose migrations, PHP fail-safe integration, React/Vite/Tailwind v4 scaffold
- `a0f3633` — Complete frontend (public, auth/2FA, customer dashboard, campaigns, subscriptions, USDT checkout, admin console, abuse prevention), Linux deployment configs/scripts, `API.md`, `SECURITY.md`, `PAYMENTS.md`, `DEPLOYMENT.md`, `COMPLETION_REPORT.md`
- `f15b539` — Production TRON TRC20 per-address scanner (`ScanTron`, `/v1/accounts/{address}/transactions/trc20`, `/wallet/gettransactioninfobyid`), Base58Check validation (`ValidateTronAddress`), `TestIntegrationScanTronAndWatchOnlyWallets`
- `e317f32` — `INSTALLATION.md`, turnkey `installer/install.sh`, registration rate limit, unused watch-only address recycling after 24h expiry, dynamic confirmation policy & wallet counts UI
- `6f822d5` — `.env.production.example` and ACME webroot SSL provisioning in `installer/install.sh`
- `7ce681e` — Boot auto-start for `postgresql`, `redis-server`, `nginx` (HTTP fallback + HTTPS), `atm-api`, `atm-worker`, and `certbot.timer`
- `21a3215` — Recorded `P12-SMTP-INTERACTIVE` resume state and ADR-013 proposal
- **Current pass (`P12-SMTP-INTERACTIVE`)**:
  - Updated `installer/install.sh` with interactive wizard (`DOMAIN`, TLS, admin email/name/password, SMTP mode self vs external, TronGrid API key, optional treasury address, optional initial watch-only deposit addresses, UFW), `--smtp-mode self|external`, `--wallet-addresses`, `--non-interactive`, self-hosted Postfix + 2048-bit OpenDKIM (`no-reply@<domain>`, `127.0.0.1:25`), auto-generated DB/session/encryption secrets, `atm-admin import-wallets`, Certbot HTTP fallback, and final Links + DNS records output.
  - Updated `backend/internal/app/auth.go` (`deliverEmail` / `sendSMTPMessage`) to support unauthenticated loopback Postfix (`127.0.0.1:25`), optional STARTTLS/465 TLS for external relays, RFC-compliant `Date` & `Message-ID` headers, and complete `last_error` recording across SMTP stages (`Mail`, `Rcpt`, `Data`, `Write`, `Close`).
  - Added `backend/internal/app/email_test.go` (`TestSendSMTPMessageLoopbackWithoutAuth`, `TestSendSMTPMessageReturnsErrorOnRejectedData`).
  - Added `import-wallets` CLI subcommand in `backend/cmd/admin/main.go` and nil-actor guard in `backend/internal/app/admin.go`.
  - Updated `INSTALLATION.md`, `docs/ROADMAP.md`, and `docs/DECISIONS.md` (ADR-013 Accepted).

## Verification Results (Latest Run)

- `bash -n installer/install.sh installer/upgrade.sh scripts/*.sh && ./installer/install.sh --help` — PASS (exit 0)
- Backend (`cd backend && go vet ./... && go test -v -count=1 ./... && go build ./cmd/api ./cmd/worker ./cmd/admin`) — PASS (exit 0; all unit + 5 DB/Redis integration tests + 2 SMTP loopback unit tests passing; 0 failures, 0 skipped)
- Frontend (`cd frontend && npm run typecheck && npm run lint && npm run test && npm run build`) — PASS (`tsc -b`, `oxlint` 0 warnings/0 errors across 66 files, `vitest run` 7/7 passed, `vite build` succeeded in 8.54s)

## Known External Blockers (Operator Production Environment Only)

- Target Ubuntu 24.04 LTS VPS host, public domain DNS (`A` record), Let's Encrypt certificate issuance on live public domain, outbound port `25/tcp` permission + `PTR` (rDNS) + SPF/DKIM/DMARC DNS records for self-hosted Postfix, live `TRON_API_KEY` (TronGrid), and public watch-only TRON (`T...`) deposit addresses.

## Next Exact Action

On your Ubuntu 24.04 LTS VPS, run:
```bash
sudo ./installer/install.sh
```
Follow the interactive prompts, then add the printed DNS records (`A`, SPF, DKIM `atm._domainkey`, DMARC, PTR) and sign in at `/login` to enable Admin TOTP 2FA and activate subscription plans.

## Local Development State

- Local `.env` still holds `APP_ENV=production` placeholders from earlier user edits; for local dev testing run `cp .env.example .env`.
- Do not mix Windows and Linux `node_modules` or binaries; run Linux tools inside WSL2 (`wsl.exe -d Ubuntu-24.04`).

## Ubuntu 24.04 Installer Follow-up (2026-12-18)

- **Issue reported**: Fresh install stopped after installing system packages because `installer/install.sh` attempted to enable the nonexistent `redis-serve` unit.
- **Fixes made**: Corrected the Redis unit name to `redis-server`, the Go worker package path to `./cmd/worker`, and three truncated `atm-worker` service references in `installer/install.sh`.
- **Files changed**: `installer/install.sh`, `docs/PROGRESS.md`.
- **Validation**: `git diff --check` passed and a repository search confirmed no remaining truncated Redis or worker references in the installer. Bash syntax/runtime checks could not run in this session because WSL and the available Bash launcher both failed with `Wsl/Service/E_UNEXPECTED` / `Bash/Service/E_UNEXPECTED`.
- **Known limitation**: This fixes the reported stop and additional deterministic typos later in the same install path; a full clean Ubuntu VPS installation has not been run here.
- **Next exact action**: Re-run `sudo ./installer/install.sh` from the repository on Ubuntu 24.04. The first attempt already installed OS packages, so rerunning should continue with the corrected unit name.
