# Design System

## 1. Design Philosophy

Build a premium, modern, minimal and professional SaaS application.

The interface should feel like a polished commercial product rather than a generic AI-generated dashboard.

Core principles:
- Simplicity over complexity.
- Functionality over decoration.
- Consistency across all pages.
- Clear visual hierarchy.
- Responsive and accessible design.
- Minimal learning curve for new users.
- Fast and lightweight interfaces.

## 2. Technology Stack

- React
- TypeScript
- Vite
- Tailwind CSS
- shadcn/ui
- Radix UI
- Lucide React
- Recharts
- Motion
- TanStack Table
- React Hook Form
- Zod
- Sonner
- next-themes

Use the shadcn MCP server to discover and install components.

Use the UI/UX Pro Max skill whenever available for design decisions.

## 3. Color System

### Dark Theme — Default

| Token | Color |
|---|---|
| Background | #0C0E12 |
| Surface | #151922 |
| Elevated surface | #1C202B |
| Border | #303644 |
| Primary | #6366F1 |
| Primary hover | #4F46E5 |
| Primary muted | #26283B |
| Text primary | #F8FAFC |
| Text secondary | #CBD5E1 |
| Text muted | #9CA3AF |
| Success | #34D399 |
| Warning | #F59E0B |
| Error | #EF4444 |
| Information | #60A5FA |

### Light Theme

| Token | Color |
|---|---|
| Background | #F8FAFC |
| Surface | #FFFFFF |
| Elevated surface | #F1F5F9 |
| Border | #E2E8F0 |
| Primary | #4F46E5 |
| Primary hover | #4338CA |
| Primary muted | #EEF2FF |
| Text primary | #0F172A |
| Text secondary | #475569 |
| Text muted | #64748B |
| Success | #059669 |
| Warning | #B45309 |
| Error | #DC2626 |
| Information | #2563EB |

Implement colors using semantic CSS variables and Tailwind theme tokens.

Never hardcode theme colors inside individual components.

Ensure accessible contrast ratios in both themes.

## 4. Typography

Primary font: Geist Sans.

Alternative font: Inter.

Monospace font: Geist Mono or JetBrains Mono.

| Element | Size | Weight |
|---|---|---|
| Page title | 28px | 600 |
| Section title | 20px | 600 |
| Card title | 16px | 500 |
| Body text | 14px | 400 |
| Secondary text | 13px | 400 |
| Labels | 13px | 500 |
| Captions | 12px | 400 |
| Statistics | 28–32px | 600 |

Use tabular numbers for prices, statistics, balances and countdown timers.

Avoid excessively large headings and decorative typography.

## 5. Spacing and Layout

Use a consistent 4px spacing system.

Standard spacing values:
- 4px
- 8px
- 12px
- 16px
- 20px
- 24px
- 32px
- 40px
- 48px

Desktop page padding: 24–32px.

Mobile page padding: 16px.

Card padding: 16–24px.

Section spacing: 24–32px.

Maintain balanced information density. Avoid unnecessary empty space.

## 6. Component Styling

### Border Radius

- Buttons: 8px
- Inputs: 8px
- Cards: 12px
- Dialogs: 12px
- Dropdown menus: 8px
- Badges: 6px
- Avatars: Fully rounded

### Buttons

Support primary, secondary, outline, ghost and destructive variants.

Default button height: 40px.

Small button height: 32px.

Use consistent icons and loading indicators.

Disable buttons while operations are in progress.

### Cards

- Subtle borders.
- Minimal shadows.
- Consistent padding.
- Clear content hierarchy.
- No unnecessary decorative gradients.
- Avoid nesting cards excessively.

### Forms

- Labels above inputs.
- Clear placeholders.
- Inline validation messages.
- Accessible error states.
- Visible focus indicators.
- Consistent field spacing.
- Disable duplicate submissions.

### Tables

- Compact and readable.
- Consistent row heights.
- Search, sorting and pagination when appropriate.
- Row action dropdown menus.
- Responsive mobile alternatives.
- Skeleton loading states.
- Meaningful empty states.

### Icons

Use Lucide React exclusively for standard interface icons.

Standard icon sizes: 16px, 18px, 20px and 24px.

Never use emojis as interface icons.

## 7. Design References

Use the following products as visual inspiration. Do not copy their branding, logos or proprietary assets.

### Linear

Website: https://linear.app/

Reference:
- Minimal dark interface.
- Sidebar navigation.
- Compact information density.
- Typography.
- Keyboard-friendly interactions.
- Subtle borders and hover states.

### Vercel

Website: https://vercel.com/

Reference:
- Dashboard layouts.
- Project management interfaces.
- Settings pages.
- Status indicators.
- Clean dialogs.
- Responsive navigation.

### Stripe

Website: https://stripe.com/

Reference:
- Billing interfaces.
- Subscription management.
- Payment history.
- Transaction details.
- Financial statistics.
- Clear payment status indicators.

### shadcn/ui

Website: https://ui.shadcn.com/

Reference:
- Component architecture.
- Accessible interactions.
- Dashboard blocks.
- Forms and dialogs.
- Sidebar components.
- Consistent component variants.

### Local Reference Images

If screenshots exist in docs/design-references/, inspect them before designing related pages.

Use references to understand layout, hierarchy, spacing and interaction patterns rather than copying entire interfaces.

## 8. User Dashboard

The user dashboard must remain simple and approachable.

Navigation:
- Overview
- Campaigns
- Subscription
- Payments
- Settings
- Support

### Overview

Display:
- Current subscription.
- Subscription expiration.
- Remaining campaign capacity.
- Total campaigns.
- Active campaigns.
- Total visits.
- Traffic overview.
- Recent campaigns.
- Create Campaign button.

Avoid unnecessary technical information.

### Campaigns

Display campaigns in a clean table on desktop and compact cards on mobile.

Include:
- Automatically generated campaign name or ID.
- Website URL.
- Destination URL.
- Campaign status.
- Visit statistics.
- Creation date.
- Action menu.

### Create Campaign Dialog

Only display two required inputs:
- Website URL (Link 1).
- Destination URL (Link 2).

Include:
- Create Campaign button.
- Cancel button.
- Input validation.
- Loading state.
- Success state.

Do not expose JSON, internal server configuration or technical routing settings.

### Campaign Details

Display:
- Campaign status.
- Website and destination URLs.
- Traffic statistics.
- Installation information for permitted integrations.
- Edit, pause, resume and delete actions.

### Subscription Page

Provide a segmented control for:
- Daily.
- Weekly.
- Monthly.

Campaign capacity options:
- 1 campaign.
- 10 campaigns.
- 50 campaigns.
- Unlimited campaigns.

Prices and availability must come from the backend.

Do not hardcode subscription prices.

Clearly indicate the current subscription and expiration date.

### USDT Checkout

Display:
- Selected subscription.
- Amount payable.
- Blockchain network.
- Deposit address.
- QR code.
- Copy address button.
- Payment status.
- Confirmation progress.
- Invoice expiration.
- Network-specific payment warnings.

Payment states:
- Awaiting payment.
- Detected.
- Confirming.
- Confirmed.
- Underpaid.
- Expired.
- Failed.

Never display a successful payment state before backend verification.

### Payment History

Display:
- Invoice ID.
- Amount.
- Network.
- Transaction hash.
- Payment status.
- Payment date.
- Subscription purchased.

Provide transaction explorer links where appropriate.

## 9. Administrator Dashboard

The admin dashboard should share the same design system as the user dashboard but support higher information density.

Navigation:
- Overview
- Users
- Campaigns
- Subscription Plans
- Payments
- Wallets
- Global Settings
- System Logs
- Announcements

### Administrator Overview

Display:
- Total users.
- Active subscribers.
- Total campaigns.
- Confirmed revenue in USDT.
- Pending payments.
- Subscription statistics.
- Recent transactions.
- System health.

### Subscription Management

Provide controls for:
- Plan duration.
- Campaign limit.
- USDT price.
- Plan availability.
- Manual subscription assignment.
- Subscription extension.

Use clear enable/disable switches and confirmation dialogs.

### Global Settings

Provide organized sections for:
- Service configuration.
- Abuse prevention.
- IP blocklists.
- IPv4 and IPv6 address management.
- CIDR range management.
- Payment configuration.
- Security.
- Maintenance.

Do not support advertising-review evasion or deceptive destination concealment.

## 10. Navigation

Desktop:
- Collapsible sidebar.
- Expanded width: approximately 240px.
- Collapsed width: approximately 64px.
- Sticky top navigation.
- Breadcrumbs where appropriate.
- Account dropdown.

Mobile:
- Sidebar replaced by a navigation drawer.
- Touch-friendly controls.
- No horizontal page overflow.
- Responsive tables or card alternatives.

## 11. Responsive Design

Use mobile-first responsive layouts.

Test at:
- 375px
- 430px
- 768px
- 1024px
- 1440px
- 1920px

Ensure all forms, dialogs, navigation menus, tables and charts work across supported screen sizes.

## 12. Animations

Use subtle animations only when they improve usability.

- Hover transitions: 100–150ms.
- Standard transitions: 150–200ms.
- Dialog transitions: 200–250ms.
- Respect prefers-reduced-motion.

Avoid distracting animations, excessive bouncing, parallax effects and unnecessary page transitions.

## 13. Charts and Statistics

Use Recharts or shadcn chart components.

Requirements:
- Responsive charts.
- Accessible labels.
- Consistent theme colors.
- Clear legends.
- Useful tooltips.
- Readable axis labels.
- Appropriate empty states.

Avoid decorative charts that provide no meaningful information.

## 14. Application States

Every data-driven page must support:
- Loading.
- Empty.
- Error.
- Success.
- Disabled.
- Unauthorized states where applicable.

Use skeletons for initial data loading.

Use Sonner for toast notifications.

Use confirmation dialogs for destructive actions.

## 15. Accessibility

Target WCAG 2.2 AA.

Requirements:
- Keyboard navigation.
- Visible focus indicators.
- Accessible form labels.
- Semantic HTML.
- Sufficient color contrast.
- Accessible dialogs.
- Screen-reader-friendly status messages.
- Touch-friendly interactive targets.

Do not communicate important status information through color alone.

## 16. Strict Design Restrictions

Do not:
- Create generic AI-looking interfaces.
- Use excessive gradients.
- Use excessive glassmorphism.
- Use oversized dashboard headings.
- Use random colors.
- Use emojis as icons.
- Introduce inconsistent component styles.
- Add unnecessary decorative elements.
- Duplicate existing reusable components.
- Hardcode dynamic backend values.
- Expose sensitive or internal configuration to users.
- Add features outside the approved project scope.

## 17. Design Validation

Before completing any frontend task:
1. Review the implementation against this document.
2. Inspect the rendered interface in a browser.
3. Verify desktop and mobile layouts.
4. Test dark and light themes.
5. Check loading, empty and error states.
6. Verify keyboard navigation.
7. Fix overflow, spacing and alignment issues.
8. Ensure components remain reusable.
9. Confirm the interface matches the approved project requirements.

This document is the single source of truth for frontend design decisions.