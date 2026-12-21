# Ad Traffic Monitor — Product Requirements

## 1. Project Overview

Build a self-hosted, multi-user, subscription-based campaign management and traffic monitoring SaaS application.

The application must run on a Linux VPS and provide a modern, responsive web interface for customers and administrators.

The platform must support customer-hosted websites, transparent destination routing, traffic analytics, subscription enforcement and automatic USDT payment verification.

## 2. Core Principles

- Minimal customer interface.
- Centralized administration.
- Secure multi-tenant architecture.
- Automatic subscription management.
- Automatic blockchain payment verification.
- Low server resource consumption.
- Production-ready deployment.
- No unnecessary customer-facing technical settings.
- No advertising-review evasion or deceptive destination concealment.

## 3. User Roles

### Customer

Customers can:
- Register and log in.
- Purchase subscriptions.
- Create campaigns within their subscription limits.
- Manage their campaigns.
- Access installation instructions.
- View traffic statistics.
- View payment history.
- Manage account settings.
- Renew subscriptions.

### Administrator

Administrators can:
- Manage users.
- Manage campaigns.
- Manage subscription plans.
- Manage payments.
- Configure payment providers.
- Manage global abuse-prevention settings.
- Monitor system health.
- View audit logs.
- Manage announcements.
- Manually grant and extend subscriptions.

## 4. Authentication

Implement:
- Email and password registration.
- Email verification.
- Secure login.
- Logout.
- Password reset.
- Session management.
- Optional customer TOTP two-factor authentication.
- Mandatory administrator TOTP before production use.
- Login rate limiting.
- Account suspension.
- Session revocation.

Never store plaintext passwords.

## 5. Customer Dashboard

Follow DESIGN.md and existing frontend rules.

Display:
- Current subscription.
- Subscription expiration date.
- Remaining subscription duration.
- Campaign capacity.
- Total campaigns.
- Active campaigns.
- Total visits.
- Traffic statistics.
- Recent campaigns.
- Announcements.
- Create Campaign button.

Navigation:
- Overview.
- Campaigns.
- Subscription.
- Payments.
- Settings.
- Support.

## 6. Campaign Management

### Campaign Creation

Require only:
1. Website URL (Link 1).
2. Destination URL (Link 2).

Automatically generate:
- Campaign ID.
- Campaign display name.
- Integration credentials.
- Creation timestamp.
- Initial campaign status.

Do not expose JSON or internal configuration to customers.

### Campaign Actions

Support:
- Create.
- Edit URLs.
- Pause.
- Resume.
- Delete.
- View details.
- View statistics.
- Retrieve installation instructions.
- Rotate integration credentials.

### Campaign Integration

Provide campaign-specific PHP integration for permitted, transparent routing and analytics.

The customer hosts their own website.

The original website must remain available if:
- The campaign is paused.
- The subscription expires.
- The platform is temporarily unavailable.
- The integration request times out.
- An unexpected API error occurs.

Validate campaign ownership and authorized website origins.

Do not implement reviewer-specific routing, advertising crawler impersonation or selective concealment of offers.

### Campaign Statuses

- Active.
- Paused.
- Expired.
- Suspended.
- Deleted.

Use soft deletion where appropriate.

## 7. Traffic Analytics

Collect privacy-conscious campaign statistics.

Support:
- Total visits.
- Destination visits.
- Daily traffic.
- Hourly traffic.
- Country distribution (via local GeoIP CIDR/MMDB database).
- Device distribution (`desktop`, `mobile`, `tablet`, `console`, `tv`, `car browser`, `smart display`, `camera`, `portable media player`, `unknown`).
- Browser distribution.
- IPv4 and IPv6 distribution.
- Bot, proxy, empty user-agent, suspicious user-agent, and access-denial counts.
- Abuse-prevention statistics.
- Date range filtering.

Do not collect unnecessary personal information.

Use aggregated statistics for dashboard queries.

## 8. Global Abuse Prevention

Administrator-only settings.

Support:
- IPv4 addresses and IPv6 addresses (without treating IPv6 alone as malicious).
- CIDR ranges.
- Bulk IP list import (blocklist, allowlist, proxy/VPN CIDR ranges).
- IP allowlists and IP blocklists.
- Proxy detection (proxy CIDR ranges and HTTP proxy/forwarding headers).
- Default global bot protection (`bot_protection_enabled`, active across all existing and future campaigns) blocking detected bots with HTTP 403 while exempting genuine Google and Facebook crawlers strictly via verified IP ownership (official Google crawler prefixes, Meta AS32934 prefixes, and optional FCrDNS), never User-Agent strings alone. Verified crawlers still pass all remaining access, blocklist, security-policy, and subscription checks, and all permitted visitors receive consistent content.
- Generic bot detection, empty user-agent detection, and configurable suspicious user-agent rules (`contains`, `prefix`, `suffix`, `exact`, `regex`).
- Configurable AND/OR security policy rules (`allow` / `deny`) evaluated consistently across root and protected subdirectory paths.
- Explicit HTTP 403 access-denied responses displaying matched rules, denial reasons, incident reference IDs, and false-positive support ticket submission.
- Rate limiting.
- Automated abuse detection.
- List validation.
- Duplicate detection.
- Import history.
- Audit logging.

Apply abuse-prevention controls consistently across the service.

Known automated traffic may be excluded from analytics or blocked for security purposes, but must not be used to conceal destinations from advertising reviewers.

## 9. Subscription Plans

Support three durations:
- Daily: 24 hours.
- Weekly: 7 days.
- Monthly: 30 days.

Support four campaign limits:
- 1.
- 10.
- 50.
- Unlimited.

Create twelve independently configurable plan combinations.

Every plan must contain:
- ID.
- Display name.
- Duration.
- Campaign limit.
- USDT price.
- Enabled status.
- Display order.
- Created timestamp.
- Updated timestamp.

All plans should initially be disabled until configured by the administrator.

## 10. Subscription Lifecycle

Statuses:
- Pending.
- Active.
- Expired.
- Cancelled.
- Suspended.

Rules:
- Activate subscriptions only after verified payment or authorized administrative action.
- Enforce campaign limits on the backend.
- Prevent concurrent requests from bypassing campaign limits.
- Unlimited plans must not have an artificial campaign limit.
- Renewals of the same plan extend the existing expiration date.
- Expired subscriptions retain campaign data.
- Expired subscriptions disable subscription-dependent functionality.
- Renewing restores eligible campaigns without overriding manual suspensions.
- Disabling a plan prevents new purchases but does not cancel existing subscriptions.
- Snapshot plan terms when creating an invoice.
- Plan price changes must not modify existing invoices.
- Prevent plan changes from silently reducing purchased entitlements.

Document upgrade and downgrade behavior before implementation.

## 11. USDT Payment System

Accept USDT only.

Initial network:
- TRON TRC20.

Design the payment system so additional networks can be added later.

Support:
- Payment invoice creation.
- Unique deposit address assignment.
- QR code generation.
- Exact payment amount.
- Invoice expiration.
- Automatic blockchain monitoring.
- Confirmation tracking.
- Automatic payment verification.
- Automatic subscription activation.
- Payment history.
- Transaction explorer links.
- Administrative reconciliation.

Never require customers to submit transaction hashes as the primary verification mechanism.

## 12. Payment Verification

Verify:
- Correct blockchain network.
- Official USDT contract.
- Correct recipient address.
- Correct token amount.
- Successful transaction execution.
- Required blockchain confirmations or finality.
- Unique transaction event identity.

Prevent:
- Duplicate payment credit.
- Fake token payments.
- Replay attacks.
- Double subscription activation.
- Race conditions.
- Incorrect network acceptance.

Handle:
- Underpayments.
- Overpayments.
- Multiple partial payments.
- Late payments.
- Expired invoices.
- Blockchain API outages.
- Transaction reorganizations.
- Failed transactions.

Use exact integer token units rather than floating-point arithmetic.

Payment states:
- Pending.
- Detected.
- Confirming.
- Confirmed.
- Underpaid.
- Overpaid.
- Expired.
- Failed.
- Manual review.

## 13. Wallet Management

Use a secure wallet-provider abstraction.

Support:
- Watch-only deposit address derivation where supported.
- Deposit address allocation.
- Balance monitoring.
- Treasury address configuration.
- Reconciliation reports.
- Secure signing-service integration.

Private keys must never be exposed to:
- Browser applications.
- API responses.
- Application logs.
- Source control.
- Unencrypted database fields.

Automatic fund consolidation must remain disabled until a secure signing mechanism and treasury configuration are provided.

Account for network transaction fees and energy requirements.

## 14. Administrator Panel

### Overview

Display:
- Total users.
- Active subscribers.
- Total campaigns.
- Confirmed revenue.
- Pending payments.
- Subscription distribution.
- Recent transactions.
- System health.

### Users

Support:
- Search.
- Pagination.
- View account.
- Suspend.
- Reactivate.
- Revoke sessions.
- Grant subscription.
- Extend subscription.
- View campaigns.
- View payment history.

### Campaigns

Support:
- Search.
- Filter by owner and status.
- View details.
- Suspend.
- Reactivate.
- Delete.
- View aggregated statistics.

### Plans

Support:
- Create.
- Edit.
- Enable.
- Disable.
- Set duration.
- Set price.
- Set campaign limit.
- Set display order.

### Payments

Support:
- Search invoices.
- View transactions.
- Filter payment status.
- Inspect verification results.
- Review exceptional payments.
- Reconcile invoices.
- Export records.

Never mark an unverified blockchain transaction as verified.

Manual subscription grants must be recorded separately.

### Settings

Support:
- Application branding.
- Application URL.
- Payment configuration.
- Global abuse prevention.
- Data retention.
- Maintenance mode.
- Security configuration.
- Announcements.

### Logs

Support:
- Application errors.
- Payment worker errors.
- Security events.
- Administrative audit logs.
- Background job status.

## 15. Public Pages

Implement:
- Landing page.
- Pricing page.
- Login.
- Registration.
- Password recovery.
- Terms of service.
- Privacy policy.
- Acceptable use policy.
- Refund policy.
- Contact page.
- Transparent access-denied and false-positive support appeal page (`/access-denied`).

Legal policy drafts must be clearly identified for operator review before production deployment.

## 16. Non-Functional Requirements

- Responsive desktop and mobile interface.
- Dark and light themes.
- Accessible components.
- Secure API authentication.
- Tenant isolation.
- Database transactions.
- Background job reliability.
- Structured logging.
- Automated backups.
- Health checks.
- Graceful shutdown.
- Configuration validation.
- Database migrations.
- Automated tests.
- API documentation.
- Linux installation documentation.

## 17. Deployment

Target:
- Ubuntu 24.04 LTS.
- Linux AMD64.
- Nginx.
- PostgreSQL.
- Redis.
- systemd.
- HTTPS.

Support local Windows development using Docker or WSL2.

Provide:
- Local development setup.
- Docker Compose development environment.
- Production build scripts.
- Linux installation script.
- Upgrade script.
- Backup script.
- Restore script.
- Uninstallation documentation.
- Environment variable template.

## 18. Definition of Done

The application is complete when:
- All approved features are implemented.
- Frontend and backend builds succeed.
- Automated tests pass.
- Database migrations work on a clean database.
- Authentication and tenant isolation are tested.
- Subscription enforcement is tested.
- Payment verification passes simulated and supported test-network scenarios.
- Responsive layouts are verified.
- Security-sensitive operations are audited.
- Linux installation is tested in an available Linux environment.
- Documentation is complete.
- No unresolved critical defects remain.
- Production-only credentials and external dependencies are documented.

Never claim live payment verification or production deployment succeeded unless actually tested.