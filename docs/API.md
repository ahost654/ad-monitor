# API Reference

Base path: `/api/v1`

Responses wrap payloads in `{"data": ...}` (with optional `"total"` on paginated admin lists). Errors return `{"error": {"code": "...", "message": "..."}}`.

## Health

- `GET /health/live` — Process liveness check (`{"status":"live"}`).
- `GET /health/ready` — Verifies PostgreSQL and Redis connectivity.

## Public

- `GET /api/v1/settings/public` — Safe branding, maintenance flag, payment network/provider label.
- `GET /api/v1/plans` — Enabled subscription plans (`price_micro` in micro-USDT, `campaign_limit` null for unlimited).
- `POST /api/v1/contact` — Rate-limited public contact form (`name`, `email`, `subject`, `message`).
- `POST /api/v1/support/tickets` — Rate-limited false-positive appeal / support ticket submission (`email`, `name`, `subject`, `message`, optional `incident_id`, `campaign_public_id`, `request_path`).

## Authentication

Session cookies (`atm_session` HttpOnly, `atm_csrf` readable) are issued on login. Mutating authenticated requests require the `X-CSRF-Token` header matching `atm_csrf`.

- `POST /api/v1/auth/register` — Register customer (`email`, `password`, `name`). Sends verification email.
- `POST /api/v1/auth/verify-email` — Consume verification token (`token`).
- `POST /api/v1/auth/resend-verification` — Rate-limited verification resend (`email`).
- `POST /api/v1/auth/login` — Authenticate (`email`, `password`, optional `code` for TOTP/recovery).
- `POST /api/v1/auth/logout` — Revoke session cookie.
- `POST /api/v1/auth/refresh` — Extend sliding session up to absolute limit.
- `POST /api/v1/auth/forgot-password` — Non-enumerating password reset request (`email`).
- `POST /api/v1/auth/reset-password` — Reset password (`token`, `password`) and revoke sessions.
- `GET /api/v1/auth/me` — Current authenticated user.
- `POST /api/v1/auth/change-password` — Change password (`current_password`, `new_password`).
- `POST /api/v1/auth/totp/setup` — Generate pending encrypted TOTP secret and `otpauth_url`.
- `POST /api/v1/auth/totp/confirm` — Confirm TOTP code (`code`), returns 8 single-use recovery codes.
- `POST /api/v1/auth/totp/disable` — Disable TOTP (`password`, `code`). Disallowed for admins in production.

## Customer Workspace

- `GET /api/v1/dashboard` — Current subscription, campaign counts, capacity, visits, recent campaigns, announcements.
- `GET /api/v1/announcements` — Published notices for customers.
- `GET /api/v1/campaigns` — List caller's non-deleted campaigns.
- `POST /api/v1/campaigns` — Create campaign (`website_url`, `destination_url`). Enforces active subscription and quota atomically.
- `GET /api/v1/campaigns/{id}` — Campaign details.
- `PATCH /api/v1/campaigns/{id}` — Update `website_url` and `destination_url`.
- `DELETE /api/v1/campaigns/{id}` — Soft-delete campaign.
- `POST /api/v1/campaigns/{id}/pause` — Pause campaign.
- `POST /api/v1/campaigns/{id}/resume` — Resume campaign (requires active subscription and no admin suspension).
- `GET /api/v1/campaigns/{id}/stats?from=YYYY-MM-DD&to=YYYY-MM-DD` — Aggregated daily, hourly, and dimension stats.
- `GET /api/v1/campaigns/{id}/integration` — PHP snippet, `key_id`, and decrypted secret for owner.
- `POST /api/v1/campaigns/{id}/rotate-credentials` — Rotate integration secret.
- `GET /api/v1/campaigns/{id}/security-events` — Classified traffic and access-denied event logs for the campaign.
- `GET /api/v1/campaigns/{id}/security-rules`, `POST /api/v1/campaigns/{id}/security-rules`, `PATCH /api/v1/campaigns/{id}/security-rules/{ruleId}`, `DELETE /api/v1/campaigns/{id}/security-rules/{ruleId}` — Campaign-scoped AND/OR security policy rules.
- `GET /api/v1/support/tickets` — Caller's submitted false-positive and support tickets.
- `GET /api/v1/subscriptions/current` — Active/latest subscription snapshot.
- `GET /api/v1/subscriptions/history` — Subscription records.
- `POST /api/v1/subscriptions/checkout` — Create or reuse open USDT invoice (`plan_id`).
- `GET /api/v1/payments` — Caller's invoices.
- `GET /api/v1/payments/{id}` and `GET /api/v1/payments/{id}/status` — Invoice state and detected transactions.

## Website Integration

- `POST /api/v1/integrations/events` — Authenticated via `X-ATM-Key`, `X-ATM-Timestamp` (±300s), `X-ATM-Signature` (HMAC-SHA256 hex of `timestamp + "." + raw_body`). Accepts `visitor_ip`, `page_url`, `request_path`, `user_agent`, `country`, and proxy `headers`. Returns transparent routing & security decision `{"data":{"redirect":bool,"access_denied":bool,"destination":string,"reason":string,"denial_reason":string,"matched_rule_id":string,"matched_rule_name":string,"incident_id":string,"support_url":string,"classification":{...,"crawler_provider":string,"crawler_verified":bool}}}`.

## Administration (`/api/v1/admin/*`)

Requires `role = 'administrator'` and, when `APP_ENV=production`, `totp_enabled = true`.

- `GET /admin/overview` — Users, subscribers, campaigns, confirmed USDT revenue, pending invoices, health.
- `GET /admin/users`, `GET /admin/users/{id}`, `POST /admin/users/{id}/suspend`, `POST /admin/users/{id}/reactivate`, `POST /admin/users/{id}/revoke-sessions`, `POST /admin/users/{id}/grant-subscription`, `POST /admin/users/{id}/extend-subscription`, `GET /admin/users/{id}/campaigns`, `GET /admin/users/{id}/payments`, `GET /admin/users/{id}/subscription`.
- `GET /admin/campaigns`, `GET /admin/campaigns/{id}/stats`, `POST /admin/campaigns/{id}/suspend`, `POST /admin/campaigns/{id}/reactivate`, `DELETE /admin/campaigns/{id}`.
- `GET /admin/plans`, `POST /admin/plans`, `PATCH /admin/plans/{id}`, `POST /admin/plans/{id}/enable`, `POST /admin/plans/{id}/disable`.
- `GET /admin/payments`, `GET /admin/payments/export` (CSV), `GET /admin/payments/{id}`, `POST /admin/payments/{id}/reconcile`, `POST /admin/payments/{id}/simulate` (development mock only).
- `GET /admin/wallets`, `POST /admin/wallets/addresses` (watch-only TRON addresses).
- `GET /admin/abuse/blocklist`, `GET /admin/abuse/allowlist`, `GET /admin/abuse/proxylist`, `GET /admin/abuse/imports`, `POST /admin/abuse/import`, `DELETE /admin/abuse/{list}/{id}`.
- `GET /admin/security/rules`, `POST /admin/security/rules`, `PATCH /admin/security/rules/{id}`, `DELETE /admin/security/rules/{id}` — Global and campaign AND/OR access-control policy rules.
- `GET /admin/security/ua-rules`, `POST /admin/security/ua-rules`, `PATCH /admin/security/ua-rules/{id}`, `DELETE /admin/security/ua-rules/{id}` — Configurable suspicious User-Agent detection rules.
- `GET /admin/security/events` — Privacy-safe traffic classification and access-denial logs.
- `GET /admin/support/tickets`, `PATCH /admin/support/tickets/{id}` — Review and resolve false-positive support tickets.
- `GET /admin/settings`, `PUT /admin/settings` — Platform settings including `bot_protection_enabled` (default `true`).
- `GET /admin/announcements`, `POST /admin/announcements`, `PATCH /admin/announcements/{id}`.
- `GET /admin/audit`, `GET /admin/health`, `GET /admin/jobs`.
