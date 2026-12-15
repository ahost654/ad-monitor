# Development Progress

## Project Status

Status: In progress

Current phase: Phase 1 — Project Foundation (finalizing frontend dependencies) / Phase 2 — Design System

Current task: Complete Phase 1 frontend setup and implement Phase 2 design system & layouts.

## Existing Assets

- DESIGN.md
- .cursor/rules/frontend.mdc
- .agents/rules/frontend.md
- .cursor/skills/ & .agents/skills/ (banner-design, brand, design, design-system, slides, ui-styling, ui-ux-pro-max)
- docs/design-references/README.md

## Development Environment

- Host operating system: Windows 11
- Linux environment: Ubuntu 24.04 under WSL2
- Project path: /mnt/d/surat/ad-traffic-monitor
- Node.js: v24.24.0 (`/home/karthik/.nvm/versions/node/v24.24.0/bin/node`)
- npm: 11.21.3
- Go: 1.27.5 linux/amd64 (`/usr/local/go/bin/go`)
- Docker Engine: 29.10.1 (PostgreSQL 16, Redis 7, Mailpit v1.21 running and healthy)
- PHP: 8.4 via Docker (`php:8.4-cli`)
- MCP servers: shadcn, context7, playwright verified

## Recovered & Verified Backend State

The previous session implemented the Go backend (`backend/`) and `docker-compose.yml` after commit `6defa26` without committing or updating `PROGRESS.md`. Recovery verified:
- Go backend compiles (`cmd/api`, `cmd/worker`, `cmd/admin`).
- Applied Goose migrations `00001_init.sql` and `00002_seed.sql` to PostgreSQL (`atm` and `atm_test`), seeding 12 disabled plans and default settings.
- Fixed `pgx` connection-busy bug in `backend/internal/app/billing.go` (`recomputeInvoice`) where `tx.Exec` ran while `tx.Query` rows were still open.
- Fixed `AdminCampaigns` visit aggregation in `backend/internal/app/admin.go`.
- Added `admin migrate` CLI subcommand in `backend/cmd/admin/main.go`.
- Added `POST /api/v1/auth/resend-verification`, `POST /api/v1/contact`, `GET /api/v1/admin/users/{id}/subscription`, `GET /api/v1/admin/abuse/imports`, and `RefreshSession` update.
- Added PostgreSQL + Redis integration tests (`backend/internal/app/integration_test.go`). All Go unit and integration tests pass.
- Implemented fail-safe PHP integration (`integrations/php/atm-monitor.php`, `README.md`, `test.php`) and verified with PHP 8.4 CLI.

## Current Task

Task ID: P1-002 / P2-001

Description: Verify frontend dependencies & build, then implement Phase 2 DESIGN.md components, dark/light themes, and customer/admin layouts.

Status: In progress

## Last Completed Task

P1-BACKEND — Recovered, audited, migrated, fixed, and integration-tested the Go backend and PHP integration.

## Files Changed

- backend/cmd/admin/main.go
- backend/internal/app/billing.go
- backend/internal/app/admin.go
- backend/internal/app/auth.go
- backend/internal/httpapi/server.go
- backend/internal/app/integration_test.go
- integrations/php/atm-monitor.php
- integrations/php/README.md
- integrations/php/test.php
- frontend/ (scaffolded Vite + React + TypeScript + Tailwind v4 + shadcn config)
- docs/ROADMAP.md
- docs/PROGRESS.md

## Commands Executed

- `go test -v -count=1 ./...` (all unit and DB integration tests passed)
- `go run ./cmd/admin migrate` (migrations 00001 and 00002 applied)
- `go build ./cmd/api ./cmd/worker ./cmd/admin` (all binaries built cleanly)
- `docker run --rm ... php:8.4-cli php test.php` (`php integration checks passed`)

## Known Defects

None.

## External Blockers

Production SMTP, TRON API credentials, watch-only/treasury configuration, domain, and TLS certificates are not available. Local development uses Mailpit and the deterministic mock payment provider.

## Latest Git Checkpoint

6defa26 (checkpoint commit pending after Phase 1 frontend verification).

## Next Exact Action

Verify frontend `tsc -b`, `oxlint`, `vitest`, and `vite build`, create a local Git checkpoint commit, then implement Phase 2 UI primitives and layouts.
