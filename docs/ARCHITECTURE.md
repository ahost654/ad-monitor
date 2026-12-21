# Ad Traffic Monitor — Technical Architecture

## 1. Architecture Strategy

Use a modular monolith.

Avoid microservices during initial development.

Maintain clear boundaries between modules so individual services can be separated later if necessary.

## 2. Technology Stack

### Frontend

- React.
- TypeScript.
- Vite.
- Tailwind CSS.
- shadcn/ui.
- Radix UI.
- Lucide React.
- TanStack Query.
- TanStack Table.
- React Router.
- React Hook Form.
- Zod.
- Recharts.
- Motion.
- Sonner.
- next-themes or an equivalent Vite-compatible theme provider.

### Backend

- Go.
- Chi HTTP router.
- pgx PostgreSQL driver.
- sqlc for type-safe database queries.
- Goose for database migrations.
- Redis client.
- Structured logging using slog.
- OpenAPI specification.

### Infrastructure

- PostgreSQL.
- Redis.
- Nginx.
- Docker Compose for local development.
- systemd for production processes.
- Let's Encrypt for HTTPS.
- Ubuntu 24.04 LTS.

### Testing

- Go testing package.
- Vitest.
- React Testing Library.
- Playwright.
- Database integration tests.
- Payment provider contract tests.

Use compatible stable dependency versions and commit dependency lockfiles.

## 3. Repository Structure

    ad-traffic-monitor/
    ├── AGENTS.md
    ├── DESIGN.md
    ├── README.md
    ├── .env.example
    ├── .gitignore
    ├── .cursor/
    │   ├── rules/
    │   └── skills/
    ├── docs/
    │   ├── REQUIREMENTS.md
    │   ├── ARCHITECTURE.md
    │   ├── ROADMAP.md
    │   ├── PROGRESS.md
    │   ├── DECISIONS.md
    │   ├── API.md
    │   ├── DEPLOYMENT.md
    │   ├── SECURITY.md
    │   ├── PAYMENTS.md
    │   └── design-references/
    ├── frontend/
    │   ├── src/
    │   │   ├── components/
    │   │   ├── layouts/
    │   │   ├── features/
    │   │   ├── pages/
    │   │   ├── hooks/
    │   │   ├── lib/
    │   │   ├── services/
    │   │   ├── types/
    │   │   └── styles/
    │   └── tests/
    ├── backend/
    │   ├── cmd/
    │   │   ├── api/
    │   │   ├── worker/
    │   │   └── admin/
    │   ├── internal/
    │   │   ├── auth/
    │   │   ├── users/
    │   │   ├── campaigns/
    │   │   ├── analytics/
    │   │   ├── subscriptions/
    │   │   ├── payments/
    │   │   ├── blockchain/
    │   │   ├── classifier/
    │   │   ├── crawlers/
    │   │   ├── geoip/
    │   │   ├── secpolicy/
    │   │   ├── wallets/
    │   │   ├── security/
    │   │   ├── settings/
    │   │   ├── audit/
    │   │   ├── config/
    │   │   └── database/
    │   ├── migrations/
    │   ├── queries/
    │   └── tests/
    ├── integrations/
    │   └── php/
    ├── installer/
    ├── scripts/
    ├── deploy/
    │   ├── nginx/
    │   └── systemd/
    └── docker-compose.yml

Preserve all existing Cursor skills and rules.

## 4. Application Components

### API Service

Responsible for:
- Authentication.
- Customer operations.
- Administrator operations.
- Campaign management.
- Subscription management.
- Invoice creation.
- Statistics queries.
- Integration authentication.
- Configuration management.

### Background Worker

Responsible for:
- Blockchain monitoring.
- Payment reconciliation.
- Subscription expiration.
- Analytics aggregation.
- Scheduled cleanup.
- Retry processing.
- Maintenance tasks.

Background tasks must be idempotent and recoverable after restarts.

### Frontend

Single React application with separate layouts and route groups for:
- Public pages.
- Authentication.
- Customer dashboard.
- Administrator dashboard.

All authorization must be enforced by the backend.

## 5. Database Schema

Use PostgreSQL as the source of truth.

Primary tables:
- users
- sessions
- email_verification_tokens
- password_reset_tokens
- user_security_settings
- plans
- subscriptions
- campaigns
- campaign_credentials
- campaign_daily_stats
- campaign_hourly_stats
- traffic_events
- payment_invoices
- blockchain_transactions
- payment_allocations
- wallet_addresses
- blockchain_scan_checkpoints
- ip_blocklist
- ip_allowlist
- ip_proxy_ranges
- suspicious_ua_rules
- security_rules
- support_tickets
- settings
- announcements
- audit_logs
- background_jobs
- outbox_events

Use UUID identifiers where appropriate.

Use UTC timestamps.

Use foreign keys, unique constraints and indexes.

All monetary values must use integer base units.

Store unlimited campaign limits as NULL or an explicitly documented unlimited representation.

## 6. API Architecture

Use versioned REST APIs.

Base path: /api/v1

### Authentication

- POST /auth/register
- POST /auth/login
- POST /auth/logout
- POST /auth/refresh
- POST /auth/verify-email
- POST /auth/forgot-password
- POST /auth/reset-password
- GET /auth/me

### Customer Campaigns

- GET /campaigns
- POST /campaigns
- GET /campaigns/{id}
- PATCH /campaigns/{id}
- DELETE /campaigns/{id}
- POST /campaigns/{id}/pause
- POST /campaigns/{id}/resume
- GET /campaigns/{id}/stats
- GET /campaigns/{id}/integration
- POST /campaigns/{id}/rotate-credentials

### Subscriptions

- GET /plans
- GET /subscriptions/current
- GET /subscriptions/history
- POST /subscriptions/checkout

### Payments

- GET /payments
- GET /payments/{id}
- GET /payments/{id}/status

### Integration

- POST /integrations/events

Integration requests must be authenticated, validated, rate-limited and scoped to the relevant campaign.

Any destination routing must be transparent and must not depend on identifying advertising reviewers.

### Administration

Use /admin as the API namespace for:
- Users.
- Campaigns.
- Plans.
- Subscriptions.
- Payments.
- Wallet configuration.
- Abuse prevention.
- Settings.
- Announcements.
- Audit logs.
- System health.

### Health

- GET /health/live
- GET /health/ready

Health endpoints must not disclose sensitive configuration.

## 7. Authentication and Security

Use secure cookie-based sessions or short-lived access tokens with rotating refresh tokens.

Requirements:
- HttpOnly cookies.
- Secure cookies in production.
- Appropriate SameSite configuration.
- CSRF protection where required.
- Argon2id password hashing.
- TOTP support.
- Session revocation.
- Role-based access control.
- Tenant ownership checks.
- Rate limiting.
- Request validation.
- Strict CORS policy.
- Security headers.
- Content Security Policy.
- Parameterized database queries.
- Secret redaction.
- Trusted reverse proxy configuration.

Never trust client-provided user IDs or subscription entitlements.

Validate URLs and restrict schemes to HTTP and HTTPS.

Do not fetch arbitrary customer URLs from the server without SSRF protections.

## 8. Subscription Enforcement

Enforce entitlements through a centralized backend service.

Campaign creation must:
- Validate the user's account.
- Validate subscription status.
- Validate campaign capacity.
- Execute quota checks and insertion atomically.
- Reject unauthorized requests.

Redis may cache subscription information.

PostgreSQL remains authoritative.

Invalidate cached entitlements after subscription changes.

## 9. Payment Architecture

Define interfaces for:
- BlockchainProvider.
- AddressProvider.
- PaymentVerifier.
- WalletSigner.
- InvoiceService.

Implement TRON TRC20 as the initial network adapter.

Use a trusted official token contract configuration.

Production configuration must not accept arbitrary token contracts supplied by customers.

### Payment Processing

1. Create invoice with immutable plan snapshot.
2. Allocate unique deposit address.
3. Monitor blockchain events.
4. Normalize transaction information.
5. Verify token, recipient, amount and transaction success.
6. Wait for required finality.
7. Record verified payment allocation.
8. Activate or renew subscription atomically.
9. Publish internal payment-confirmed event.
10. Update customer-facing invoice status.

Use database uniqueness constraints and idempotency keys.

Persist scan checkpoints.

Support overlapping scan windows to recover missed events.

Handle chain reorganizations and provider failures.

## 10. Wallet Security

Separate blockchain monitoring from transaction signing.

The public API service must not possess unrestricted treasury signing credentials.

Prefer watch-only monitoring.

Production signing must use a dedicated secure signer or an appropriately configured custody provider.

Do not automatically sweep funds during development.

Do not generate or expose real private keys in fixtures.

## 11. Analytics Architecture

Collect only necessary traffic information.

Use append-only events or durable buffered ingestion.

Aggregate traffic into hourly and daily statistics.

Dashboard queries should read aggregated data rather than repeatedly scanning raw events.

Apply configurable retention policies.

Avoid retaining raw IP addresses longer than necessary.

Exclude automated abuse traffic from relevant analytics metrics consistently.

## 12. Caching

Use Redis for:
- Rate limiting.
- Short-lived cache entries.
- Session support where appropriate.
- Temporary coordination.
- Background job coordination where appropriate.

Do not rely on Redis as the sole source of payment or subscription records.

## 13. Frontend Architecture

Organize features by domain:
- auth
- dashboard
- campaigns
- subscriptions
- payments
- account
- admin

Use:
- Shared API client.
- Typed API contracts.
- Query caching.
- Central error handling.
- Reusable components.
- Semantic design tokens.
- Route-level code splitting.
- Protected route layouts.

Follow DESIGN.md.

Read relevant installed Cursor skills before implementing UI.

## 14. Configuration

Provide .env.example containing placeholders for:
- APP_ENV
- APP_URL
- API_PORT
- DATABASE_URL
- REDIS_URL
- SESSION_SECRET
- ENCRYPTION_KEY
- SMTP_HOST
- SMTP_PORT
- SMTP_USERNAME
- SMTP_PASSWORD
- TRON_API_URL
- TRON_API_KEY
- PAYMENT_NETWORK
- PAYMENT_CONFIRMATION_POLICY
- WALLET_PROVIDER
- TREASURY_ADDRESS

- Validate configuration at startup.
- Configure `TRUSTED_PROXY`, optional `TRUSTED_PROXY_CIDRS`, and optional `CRAWLER_FCRDNS` cleanly so proxy headers are never accepted from untrusted peers.

Never commit real secrets.

Development must use mock payment providers by default.

Production must reject mock payment verification.

## 15. Deployment Architecture

Nginx:
- Terminates HTTPS.
- Serves frontend static files.
- Proxies API requests.
- Applies request size limits.
- Applies appropriate security headers.

systemd:
- Manages API process.
- Manages background worker.
- Restarts failed services.
- Runs processes with restricted permissions.

PostgreSQL and Redis:
- Listen on private or local interfaces.
- Require appropriate authentication.
- Must not be exposed publicly.

## 16. Observability

Implement:
- Structured application logs.
- Request IDs.
- Error tracking hooks.
- Health endpoints.
- Worker heartbeat.
- Database health checks.
- Payment scan lag monitoring.
- Administrative audit events.

Never log private keys, passwords or authentication tokens.

## 17. Testing Strategy

### Unit Tests

Test:
- Subscription calculations.
- Campaign quotas.
- URL validation.
- Payment verification.
- Integer amount calculations.
- IP and CIDR validation.
- Authorization logic.

### Integration Tests

Test:
- Database migrations.
- Registration and login.
- Tenant isolation.
- Concurrent campaign creation.
- Payment reconciliation.
- Duplicate blockchain events.
- Subscription activation.
- Expiration processing.
- Worker restart recovery.

### End-to-End Tests

Test:
- Registration.
- Login.
- Campaign management.
- Subscription selection.
- Simulated payment confirmation.
- Administrator plan configuration.
- Account suspension.
- Responsive navigation.

## 18. Architectural Decisions

Record significant decisions in docs/DECISIONS.md.

Do not silently change the approved technology stack.

Document alternatives, trade-offs and migration implications.

Prefer simple, maintainable implementations over unnecessary abstraction.