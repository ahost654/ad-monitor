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

- [ ] Initialize React TypeScript Vite frontend.
- [ ] Initialize Go backend.
- [ ] Configure Tailwind CSS.
- [ ] Initialize shadcn/ui.
- [ ] Install required frontend dependencies.
- [ ] Configure linting and formatting.
- [ ] Configure TypeScript strict mode.
- [ ] Create Docker Compose development environment.
- [ ] Configure PostgreSQL.
- [ ] Configure Redis.
- [ ] Implement configuration validation.
- [ ] Implement database connectivity.
- [ ] Implement database migrations.
- [ ] Implement health endpoints.
- [ ] Create initial automated tests.

## Phase 2 — Design System

- [ ] Implement DESIGN.md design tokens.
- [ ] Implement dark theme.
- [ ] Implement light theme.
- [ ] Configure typography.
- [ ] Create reusable UI components.
- [ ] Create customer dashboard layout.
- [ ] Create administrator dashboard layout.
- [ ] Create responsive sidebar.
- [ ] Create mobile navigation.
- [ ] Create shared page headers.
- [ ] Create loading states.
- [ ] Create empty states.
- [ ] Create error states.
- [ ] Verify accessibility.
- [ ] Inspect layouts using browser tools.

## Phase 3 — Authentication

- [ ] Create user database schema.
- [ ] Implement registration.
- [ ] Implement login.
- [ ] Implement logout.
- [ ] Implement password hashing.
- [ ] Implement session management.
- [ ] Implement email verification.
- [ ] Implement password reset.
- [ ] Implement TOTP.
- [ ] Implement role-based authorization.
- [ ] Implement rate limiting.
- [ ] Build authentication pages.
- [ ] Build account settings.
- [ ] Implement administrator bootstrap command.
- [ ] Test authentication and authorization.

## Phase 4 — Campaign Management

- [ ] Create campaign database schema.
- [ ] Implement campaign CRUD.
- [ ] Implement campaign ownership checks.
- [ ] Implement campaign status transitions.
- [ ] Implement URL validation.
- [ ] Implement integration credentials.
- [ ] Implement credential rotation.
- [ ] Implement permitted PHP integration.
- [ ] Implement fail-safe integration behavior.
- [ ] Build campaign listing page.
- [ ] Build two-input campaign creation dialog.
- [ ] Build campaign details page.
- [ ] Build campaign editing.
- [ ] Build campaign pause and resume.
- [ ] Build campaign deletion.
- [ ] Build installation instructions.
- [ ] Test campaign operations.
- [ ] Test cross-tenant access prevention.

## Phase 5 — Subscription System

- [ ] Create plans database schema.
- [ ] Create subscriptions database schema.
- [ ] Seed twelve disabled plan combinations.
- [ ] Implement plan management.
- [ ] Implement subscription lifecycle.
- [ ] Implement campaign entitlement enforcement.
- [ ] Implement atomic campaign quota checks.
- [ ] Implement subscription expiration.
- [ ] Implement renewal calculations.
- [ ] Implement manual subscription grants.
- [ ] Build subscription selection page.
- [ ] Build subscription status components.
- [ ] Build administrator plan management.
- [ ] Test all campaign limits.
- [ ] Test concurrent quota enforcement.
- [ ] Test expiration and renewal.

## Phase 6 — USDT Payments

- [ ] Create invoice database schema.
- [ ] Create transaction database schema.
- [ ] Create wallet address database schema.
- [ ] Define blockchain provider interface.
- [ ] Define wallet provider interface.
- [ ] Implement deterministic mock provider.
- [ ] Implement TRON network adapter.
- [ ] Implement official USDT token validation.
- [ ] Implement invoice creation.
- [ ] Implement deposit address allocation.
- [ ] Implement QR code generation.
- [ ] Implement blockchain event monitoring.
- [ ] Implement durable scan checkpoints.
- [ ] Implement confirmation tracking.
- [ ] Implement payment reconciliation.
- [ ] Implement partial payment handling.
- [ ] Implement overpayment handling.
- [ ] Implement late payment handling.
- [ ] Implement duplicate payment prevention.
- [ ] Implement atomic subscription activation.
- [ ] Build payment checkout page.
- [ ] Build payment history.
- [ ] Build administrator payment management.
- [ ] Build wallet configuration interface.
- [ ] Test simulated payment scenarios.
- [ ] Test supported blockchain test-network scenarios where available.
- [ ] Document production wallet configuration.

Do not perform real blockchain transfers during development.

## Phase 7 — Analytics

- [ ] Implement traffic event schema.
- [ ] Implement authenticated event ingestion.
- [ ] Implement event validation.
- [ ] Implement privacy-conscious data collection.
- [ ] Implement hourly aggregation.
- [ ] Implement daily aggregation.
- [ ] Implement analytics queries.
- [ ] Implement date filters.
- [ ] Build customer overview statistics.
- [ ] Build campaign statistics.
- [ ] Build traffic charts.
- [ ] Build administrator statistics.
- [ ] Implement data retention.
- [ ] Test analytics accuracy.

## Phase 8 — Global Abuse Prevention

- [ ] Implement IP blocklist schema.
- [ ] Implement IP allowlist schema.
- [ ] Implement IPv4 validation.
- [ ] Implement IPv6 validation.
- [ ] Implement CIDR validation.
- [ ] Implement bulk list import.
- [ ] Implement duplicate detection.
- [ ] Implement consistent abuse-prevention controls.
- [ ] Implement audit logging.
- [ ] Build administrator abuse-prevention settings.
- [ ] Test address and range matching.
- [ ] Test rate limiting.

## Phase 9 — Administrator Panel

- [ ] Build administrator overview.
- [ ] Build user management.
- [ ] Build campaign management.
- [ ] Build subscription management.
- [ ] Build payment management.
- [ ] Build reconciliation interface.
- [ ] Build global settings.
- [ ] Build announcements.
- [ ] Build audit logs.
- [ ] Build system health interface.
- [ ] Implement administrative permission checks.
- [ ] Test administrative actions.

## Phase 10 — Public Website

- [ ] Build landing page.
- [ ] Build pricing page.
- [ ] Build contact page.
- [ ] Draft terms of service.
- [ ] Draft privacy policy.
- [ ] Draft acceptable use policy.
- [ ] Draft refund policy.
- [ ] Add SEO metadata.
- [ ] Verify responsive layouts.
- [ ] Clearly flag legal documents for operator review.

## Phase 11 — Security and Reliability

- [ ] Review authentication security.
- [ ] Review tenant isolation.
- [ ] Review API authorization.
- [ ] Review CSRF protection.
- [ ] Review CORS configuration.
- [ ] Review secret management.
- [ ] Review payment idempotency.
- [ ] Review database transaction boundaries.
- [ ] Review URL validation and SSRF risks.
- [ ] Review dependency vulnerabilities.
- [ ] Implement graceful shutdown.
- [ ] Implement worker retries.
- [ ] Implement worker recovery.
- [ ] Implement log redaction.
- [ ] Implement backup procedures.
- [ ] Test restore procedures.

## Phase 12 — Linux Deployment

- [ ] Create production frontend build.
- [ ] Create backend Linux binaries.
- [ ] Create Nginx configuration.
- [ ] Create systemd service definitions.
- [ ] Create Linux installation script.
- [ ] Create upgrade script.
- [ ] Create backup script.
- [ ] Create restore script.
- [ ] Create deployment documentation.
- [ ] Create administrator setup documentation.
- [ ] Test clean Linux installation where environment permits.
- [ ] Verify restart recovery.
- [ ] Verify production configuration validation.

## Phase 13 — Final Validation

- [ ] Run backend unit tests.
- [ ] Run backend integration tests.
- [ ] Run frontend unit tests.
- [ ] Run end-to-end tests.
- [ ] Run TypeScript checks.
- [ ] Run lint checks.
- [ ] Run production builds.
- [ ] Verify mobile layouts.
- [ ] Verify desktop layouts.
- [ ] Verify both themes.
- [ ] Verify subscription enforcement.
- [ ] Verify simulated payment activation.
- [ ] Verify administrator permissions.
- [ ] Verify database migrations.
- [ ] Verify backup and restore.
- [ ] Review remaining TODO and FIXME comments.
- [ ] Remove unused mock production code.
- [ ] Review documentation.
- [ ] Record all external blockers.
- [ ] Create final completion report.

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