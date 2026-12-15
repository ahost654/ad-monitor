
description: Mandatory frontend architecture, UI/UX, styling and design system rules
globs: ["frontend/**/*", "**/*.tsx", "**/*.jsx", "**/*.css", "**/*.scss"]
alwaysApply: true

# Frontend Development Rules

## Mandatory Instructions

- Read @DESIGN.md before creating or modifying any frontend component.
- Treat DESIGN.md as the single source of truth for visual design.
- Read project requirements and architecture documentation before implementing features.
- Do not introduce features outside the approved project scope.
- Maintain visual consistency across all user and administrator pages.

## Available Tools

Use the following tools whenever available:

- shadcn MCP server for discovering and installing UI components.
- UI/UX Pro Max skill for design decisions.
- Context7 MCP for current library documentation.
- Playwright MCP for browser inspection and responsive testing.

If a tool is unavailable, continue using the installed component library and documented design system.

Never pretend to have used an unavailable tool.

## Technology Stack

- React with TypeScript.
- Vite.
- Tailwind CSS.
- shadcn/ui.
- Radix UI.
- Lucide React.
- Recharts.
- Motion.
- TanStack Table.
- React Hook Form.
- Zod.
- Sonner.
- next-themes.

Initialize missing dependencies when necessary.

Do not introduce alternative frameworks or component libraries without justification and approval.

## Component Rules

- Search existing project components before creating new components.
- Search the shadcn registry using MCP before implementing custom UI primitives.
- Prefer existing shadcn components over custom implementations.
- Build reusable and composable components.
- Avoid duplicated code.
- Separate business logic from presentation.
- Use TypeScript interfaces and strict typing.
- Avoid unnecessary use of any.
- Keep components focused and maintainable.

## Styling Rules

- Follow the design tokens defined in DESIGN.md.
- Use semantic CSS variables.
- Use Tailwind utility classes.
- Do not hardcode theme-specific colors.
- Support both dark and light themes.
- Use consistent spacing and border radii.
- Use Geist or Inter typography.
- Use Lucide React for icons.
- Avoid excessive shadows, gradients and glassmorphism.
- Avoid unnecessary inline styles.
- Avoid generic AI-generated dashboard aesthetics.

## Design References

Use Linear, Vercel, Stripe and shadcn/ui as visual references.

Inspect screenshots in @docs/design-references/ when available.

Use these references for:

- Navigation.
- Information hierarchy.
- Component styling.
- Dashboard layouts.
- Typography.
- Billing interfaces.
- Responsive behavior.

Do not copy proprietary branding or assets.

## User Experience

- Keep the user dashboard minimal.
- Keep technical configuration hidden from ordinary users.
- Use clear, concise interface labels.
- Provide meaningful empty states.
- Provide skeleton loading states.
- Provide actionable error messages.
- Provide toast notifications for operation results.
- Confirm destructive actions.
- Prevent duplicate submissions.
- Make interactive controls keyboard accessible.

## Responsive Design

Implement mobile-first layouts.

Test at:

- 375px
- 430px
- 768px
- 1024px
- 1440px
- 1920px

Ensure:

- No horizontal page overflow.
- Responsive navigation.
- Responsive dialogs.
- Responsive charts.
- Mobile-friendly tables.
- Touch-friendly controls.
- Readable text at every screen size.

## Data and Security

- Never expose secrets or private keys to the frontend.
- Never expose internal server configuration.
- Never hardcode production API credentials.
- Never hardcode subscription prices or campaign limits.
- Never trust frontend-only validation for sensitive operations.
- Never simulate successful payments in production.
- Use backend-provided data for payment and subscription states.
- Use mock data only during explicitly approved prototyping.
- Clearly distinguish mock data from real data.

## Implementation Workflow

Before implementing:

1. Read DESIGN.md.
2. Read relevant project requirements.
3. Inspect existing components.
4. Inspect relevant design references.
5. Identify appropriate shadcn components.
6. Plan the component structure.

During implementation:

1. Reuse existing components.
2. Follow the design system.
3. Implement responsive behavior.
4. Include loading, empty and error states.
5. Maintain strict TypeScript typing.

After implementation:

1. Run TypeScript checks.
2. Run linting.
3. Run the frontend build.
4. Inspect the rendered page using browser tools when available.
5. Test desktop and mobile layouts.
6. Test dark and light themes.
7. Fix visual and functional inconsistencies.

Do not claim that a page is complete if validation fails.

## Final Quality Standard

Every interface should look like a polished commercial SaaS product.

Prioritize usability, consistency, performance, accessibility and maintainability over decorative complexity.
