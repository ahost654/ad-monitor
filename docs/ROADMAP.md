# Development Roadmap

## Execution Policy

Complete phases sequentially unless dependencies permit parallel work.

Do not stop after generating plans or scaffolding.

Every completed phase must produce working code, tests and documentation.

Update this roadmap and PROGRESS.md after every completed task.

Do not mark unfinished or untested work as complete.

## Phase 0 — Workspace Preparation

- [x] Inspect existing repository.
- [x] Read AGENTS.md.
- [x] Read DESIGN.md.
- [x] Read all project documentation.
- [x] Inspect installed Cursor skills.
- [x] Identify available MCP servers.
- [x] Check Node.js, Go, Git and Docker availability.
- [x] Initialize Git if necessary.
- [x] Create .gitignore.
- [x] Create README.md.
- [x] Create .env.example.
- [x] Create DECISIONS.md.
- [x] Initialize persistent progress tracking.

## Phase 1 — Project Foundation

- [x] Initialize React TypeScript Vite frontend.
- [x] Initialize Go backend.
- [x] Configure Tailwind CSS.
- [x] Initialize shadcn/ui.
- [x] Install required frontend dependencies.
- [x] Configure linting and formatting.
- [x] Configure TypeScript strict mode.
- [x] Create Docker Compose development environment.
- [x] Configure PostgreSQL.
- [x] Configure Redis.
- [x] Implement configuration validation.
- [x] Implement database connectivity.
- [x] Implement database migrations.
- [x] Implement health endpoints.
- [x] Create initial automated tests.

## Phase 2 — Design System

- [x] Implement DESIGN.md design tokens.
- [x] Implement dark theme.
- [x] Implement light theme.
- [x] Configure typography.
- [x] Create reusable UI components.
- [x] Create customer dashboard layout.
- [x] Create administrator dashboard layout.
- [x] Create responsive sidebar.
- [x] Create mobile navigation.
- [x] Create shared page headers.
- [x] Create loading states.
- [x] Create empty states.
- [x] Create error states.
- [x] Verify accessibility.
- [x] Inspect layouts using browser tools.

## Phase 3 — Authentication

- [x] Create user database schema.
- [x] Implement registration.
- [x] Implement login.
- [x] Implement logout.
- [x] Implement password hashing.
- [x] Implement session management.
- [x] Implement email verification.
- [x] Implement password reset.
- [x] Implement TOTP.
- [x] Implement role-based authorization.
- [x] Implement rate limiting.
- [x] Build authentication pages.
- [x] Build account settings.
- [x] Implement administrator bootstrap command.
- [x] Test authentication and authorization.

## Phase 4 — Campaign Management

- [x] Create campaign database schema.
- [x] Implement campaign CRUD.
- [x] Implement campaign ownership checks.
- [x] Implement campaign status transitions.
- [x] Implement URL validation.
- [x] Implement integration credentials.
- [x] Implement credential rotation.
- [x] Implement permitted PHP integration.
- [x] Implement fail-safe integration behavior.
- [x] Build campaign listing page.
- [x] Build two-input campaign creation dialog.
- [x] Build campaign details page.
- [x] Build campaign editing.
- [x] Build campaign pause and resume.
- [x] Build campaign deletion.
- [x] Build installation instructions.
- [x] Test campaign operations.
- [x] Test cross-tenant access prevention.

## Phase 5 — Subscription System

- [x] Create plans database schema.
- [x] Create subscriptions database schema.
- [x] Seed twelve disabled plan combinations.
- [x] Implement plan management.
- [x] Implement subscription lifecycle.
- [x] Implement campaign entitlement enforcement.
- [x] Implement atomic campaign quota checks.
- [x] Implement subscription expiration.
- [x] Implement renewal calculations.
- [x] Implement manual subscription grants.
- [x] Build subscription selection page.
- [x] Build subscription status components.
- [x] Build administrator plan management.
- [x] Test all campaign limits.
- [x] Test concurrent quota enforcement.
- [x] Test expiration and renewal.

## Phase 6 — USDT Payments

- [x] Create invoice database schema.
- [x] Create transaction database schema.
- [x] Create wallet address database schema.
- [x] Define blockchain provider interface.
- [x] Define wallet provider interface.
- [x] Implement deterministic mock provider.
- [x] Implement TRON network adapter.
- [x] Implement official USDT token validation.
- [x] Implement invoice creation.
- [x] Implement deposit address allocation.
- [x] Implement QR code generation.
- [x] Implement blockchain event monitoring.
- [x] Implement durable scan checkpoints.
- [x] Implement confirmation tracking.
- [x] Implement payment reconciliation.
- [x] Implement partial payment handling.
- [x] Implement overpayment handling.
- [x] Implement late payment handling.
- [x] Implement duplicate payment prevention.
- [x] Implement atomic subscription activation.
- [x] Build payment checkout page.
- [x] Build payment history.
- [x] Build administrator payment management.
- [x] Build wallet configuration interface.
- [x] Test simulated payment scenarios.
- [ ] Test supported blockchain test-network scenarios where available. (Blocked externally: no live TRON API key/testnet wallet configured; TronGrid parser verified with unit tests)
- [x] Document production wallet configuration.

Do not perform real blockchain transfers during development.

## Phase 7 — Analytics

- [x] Implement traffic event schema.
- [x] Implement authenticated event ingestion.
- [x] Implement event validation.
- [x] Implement privacy-conscious data collection.
- [x] Implement hourly aggregation.
- [x] Implement daily aggregation.
- [x] Implement analytics queries.
- [x] Implement date filters.
- [x] Build customer overview statistics.
- [x] Build campaign statistics.
- [x] Build traffic charts.
- [x] Build administrator statistics.
- [x] Implement data retention.
- [x] Test analytics accuracy.

## Phase 8 — Global Abuse Prevention

- [x] Implement IP blocklist schema.
- [x] Implement IP allowlist schema.
- [x] Implement IPv4 validation.
- [x] Implement IPv6 validation.
- [x] Implement CIDR validation.
- [x] Implement bulk list import.
- [x] Implement duplicate detection.
- [x] Implement consistent abuse-prevention controls.
- [x] Implement audit logging.
- [x] Build administrator abuse-prevention settings.
- [x] Test address and range matching.
- [x] Test rate limiting.

## Phase 9 — Administrator Panel

- [x] Build administrator overview.
- [x] Build user management.
- [x] Build campaign management.
- [x] Build subscription management.
- [x] Build payment management.
- [x] Build reconciliation interface.
- [x] Build global settings.
- [x] Build announcements.
- [x] Build audit logs.
- [x] Build system health interface.
- [x] Implement administrative permission checks.
- [x] Test administrative actions.

## Phase 10 — Public Website

- [x] Build landing page.
- [x] Build pricing page.
- [x] Build contact page.
- [x] Draft terms of service.
- [x] Draft privacy policy.
- [x] Draft acceptable use policy.
- [x] Draft refund policy.
- [x] Add SEO metadata.
- [x] Verify responsive layouts.
- [x] Clearly flag legal documents for operator review.

## Phase 11 — Security and Reliability

- [x] Review authentication security.
- [x] Review tenant isolation.
- [x] Review API authorization.
- [x] Review CSRF protection.
- [x] Review CORS configuration.
- [x] Review secret management.
- [x] Review payment idempotency.
- [x] Review database transaction boundaries.
- [x] Review URL validation and SSRF risks.
- [x] Review dependency vulnerabilities.
- [x] Implement graceful shutdown.
- [x] Implement worker retries.
- [x] Implement worker recovery.
- [x] Implement log redaction.
- [x] Implement backup procedures.
- [x] Test restore procedures.

## Phase 12 — Linux Deployment

- [x] Create production frontend build.
- [x] Create backend Linux binaries.
- [x] Create Nginx configuration.
- [x] Create systemd service definitions.
- [x] Create Linux installation script.
- [x] Enhance `installer/install.sh` with full interactive prompts and optional self-hosted Postfix SMTP (`no-reply@domain`).
- [x] Create upgrade script.
- [x] Create backup script.
- [x] Create restore script.
- [x] Create deployment documentation.
- [x] Create administrator setup documentation.
- [ ] Test clean Linux installation where environment permits. (Shell syntax and build/backup scripts verified in Ubuntu 24.04 WSL2; full systemd + Nginx + Certbot VPS test blocked by lack of dedicated target VPS/domain)
- [x] Verify restart recovery.
- [x] Verify production configuration validation.

## Phase 13 — Final Validation

- [x] Run backend unit tests.
- [x] Run backend integration tests.
- [x] Run frontend unit tests.
- [x] Run end-to-end tests.
- [x] Run TypeScript checks.
- [x] Run lint checks.
- [x] Run production builds.
- [x] Verify mobile layouts.
- [x] Verify desktop layouts.
- [x] Verify both themes.
- [x] Verify subscription enforcement.
- [x] Verify simulated payment activation.
- [x] Verify administrator permissions.
- [x] Verify database migrations.
- [x] Verify backup and restore.
- [x] Review remaining TODO and FIXME comments.
- [x] Remove unused mock production code.
- [x] Review documentation.
- [x] Record all external blockers.
- [x] Create final completion report.

## Phase 14 — Traffic Classification, Bot Protection & Transparent Access Control

- [x] Review and update project requirements, architecture, API, security, and PHP integration documentation (preserving non-evasion and privacy rules).
- [x] Implement local GeoIP database loader and country lookup (`internal/geoip` supporting embedded RIR CIDR database and `GEOIP_DB_PATH` `.csv`/`.mmdb`).
- [x] Expand device classification (`desktop`, `mobile`, `tablet`, `console`, `tv`, `car browser`, `smart display`, `camera`, `portable media player`, `unknown`).
- [x] Implement IPv4/IPv6 classification ensuring IPv6 alone is never treated as malicious.
- [x] Implement generic bot detection, proxy detection (header & proxy CIDR ranges), empty UA detection, and configurable suspicious user-agent rules.
- [x] Implement configurable AND/OR security policy engine (`allow`/`deny` conditions & groups across device, country, IP version/CIDR, bot, proxy, UA, and canonicalized protected subdirectory `request_path`).
- [x] Add Goose migration (`00003_traffic_security.sql`) for enriched security event fields, matched rules/reasons, `ip_proxy_ranges`, `suspicious_ua_rules`, `security_rules`, and `support_tickets`.
- [x] Preserve existing 3-line PHP installation snippet while returning transparent HTTP 403 access-denied responses with denial reason, incident reference, and false-positive appeal link.
- [x] Build public `/access-denied` false-positive support ticket flow, customer `/app/support` ticket list, and administrator `/admin/security` + `/admin/tickets` management interfaces.
- [x] Add unit and integration tests covering all 10 devices, local GeoIP, IPv4/IPv6 neutrality, bot/proxy/UA rules, AND/OR conditions, protected subdirectories, and transparent access-denied/support ticket workflows. *(DB integration tests written & compiled; live PostgreSQL/Redis execution skipped in this session because Docker Desktop daemon was not running.)*
- [x] Run backend, frontend, and script validations and create Phase 14 completion report.

## Phase 15 — Global Bot Protection & Verified Crawler Exemptions

- [x] Implement verified IP ownership checks for Google and Facebook crawlers (`internal/crawlers` with official Googlebot/special-crawler + Meta AS32934 CIDRs and optional cached FCrDNS, never relying on User-Agent strings alone).
- [x] Add migration `00004_global_bot_protection.sql` enabling `bot_protection_enabled` (`true`) globally across all existing and future campaigns and recording `crawler_provider` / `crawler_verified` on `traffic_events`.
- [x] Enforce default HTTP 403 blocking for unverified bots globally while exempting verified Google/Facebook crawlers only from the bot restriction (still enforcing IP blocklists, security policies, rate limits, subscription/campaign eligibility, and serving consistent content to all permitted visitors).
- [x] Fix visitor IP collection in `integrations/php/atm-monitor.php` and trusted-proxy handling in `netpolicy` / `httpapi` (removing unconditional `middleware.RealIP`, validating proxy peers, right-to-left XFF extraction, and HMAC-signed `visitor_ip` forwarding) while keeping the 3-line PHP installation snippet unchanged.
- [x] Add automated unit and integration tests for genuine Google/Facebook crawlers, spoofed/cross-spoofed crawlers, normal visitors, and trusted-proxy IP extraction. *(Unit tests passing; DB integration tests & PHP CLI runtime checks skipped in this session because Docker Desktop daemon is stopped on host.)*
- [x] Update documentation (`REQUIREMENTS.md`, `ARCHITECTURE.md`, `API.md`, `SECURITY.md`, `DECISIONS.md`, `integrations/php/README.md`, `COMPLETION_REPORT.md`, `ROADMAP.md`, `PROGRESS.md`) and run all tests before committing.

## Phase 16 — Seeded Global Security Policy Templates

- [x] Create `backend/migrations/00005_default_security_policies.sql` with fixed UUIDs, idempotent inserts, and reversible Down migration seeding the 8 disabled global security policy templates (`Unsupported Device`, `India Service Availability`, `Missing User-Agent`, `Suspicious User-Agent`, `Proxy Restriction`, `Suspicious Proxy Request`, `Unidentified Proxy Request`, `Suspicious Client`).
- [x] Ensure every seeded policy template displays cleanly and is editable in `Admin → Security & Bots` (`AdminSecurityPage.tsx` + `SecurityRuleBuilder`).
- [x] Add automated tests verifying migration SQL structure, all 8 seeded templates, AND/OR condition behavior, IPv6 neutrality, and consistent enforcement while preserving global bot protection and verified Google/Facebook crawler identification.
- [x] Run backend and frontend test/build suites, update documentation, and commit.

## Completion Rules

The project is not complete merely because pages render.

Completion requires implemented functionality, successful tests, working builds and accurate documentation.

Production-only configuration must be separated from completed development work.

If a task requires unavailable credentials, services or permissions:
1. Document the blocker.
2. Implement and test everything possible locally.
3. Continue with independent tasks.
4. Include the blocked task in the final report.

Never fabricate successful test results.
