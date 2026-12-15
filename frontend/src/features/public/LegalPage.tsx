import { AlertTriangle } from 'lucide-react'
import { Card, CardContent } from '@/components/ui/card'
import { usePublicSettings } from '@/hooks/use-public-settings'

type DocKind = 'terms' | 'privacy' | 'acceptable-use' | 'refund'

const DOCS: Record<DocKind, { title: string; sections: { heading: string; body: string }[] }> = {
  terms: {
    title: 'Terms of Service (Draft)',
    sections: [
      {
        heading: '1. Service Scope',
        body: 'The platform provides campaign management, permitted transparent destination routing, and privacy-conscious traffic analytics for customer-owned websites.',
      },
      {
        heading: '2. Account Responsibilities',
        body: 'You are responsible for maintaining the security of your credentials, verifying your email address, and ensuring that all connected websites and destinations comply with applicable laws.',
      },
      {
        heading: '3. Subscriptions and Quotas',
        body: 'Active campaign capacity is governed by your active subscription plan. Expired subscriptions preserve campaign records while suspending routing and new campaign creation until renewed.',
      },
    ],
  },
  privacy: {
    title: 'Privacy Policy (Draft)',
    sections: [
      {
        heading: '1. Account Information',
        body: 'We store account email addresses, display names, hashed passwords (Argon2id), and encrypted security settings strictly to authenticate and operate your account.',
      },
      {
        heading: '2. Traffic Event Privacy',
        body: 'Raw visitor IP addresses are not persisted in traffic event records. Events retain a rotated daily hash, coarse device and browser families, and optional two-letter country codes supplied by edge headers.',
      },
      {
        heading: '3. Data Retention',
        body: 'Raw traffic events are pruned according to the administrator-configured retention window after aggregation into daily and hourly summaries.',
      },
    ],
  },
  'acceptable-use': {
    title: 'Acceptable Use Policy (Draft)',
    sections: [
      {
        heading: '1. Permitted Routing Only',
        body: 'Destination routing must remain transparent and uniform for all eligible visitors. Deceptive cloaking, advertising-review evasion, and crawler impersonation are strictly prohibited.',
      },
      {
        heading: '2. Prohibited Targets',
        body: 'Campaign URLs must not target internal network addresses, malware distribution endpoints, phishing pages, or unauthorized third-party infrastructure.',
      },
      {
        heading: '3. Enforcement',
        body: 'Administrators may suspend campaigns or accounts that violate this policy or trigger abuse-prevention controls.',
      },
    ],
  },
  refund: {
    title: 'Refund Policy (Draft)',
    sections: [
      {
        heading: '1. USDT TRC20 Payments',
        body: 'Subscription invoices are payable in USDT on the TRON TRC20 network. Exact invoice amounts are locked at invoice creation.',
      },
      {
        heading: '2. Underpayments, Late Payments, and Overpayments',
        body: 'Transfers received after invoice expiration or below the invoiced amount are flagged for administrative review rather than automatically activated.',
      },
      {
        heading: '3. Refund Requests',
        body: 'Exceptional payment disputes or overpayments may be reviewed by the platform operator via the support contact channel.',
      },
    ],
  },
}

export default function LegalPage({ kind }: { kind: DocKind }) {
  const { data: settings } = usePublicSettings()
  const doc = DOCS[kind]

  return (
    <section className="py-14 sm:py-20">
      <div className="mx-auto max-w-3xl px-4 sm:px-6 space-y-6">
        <h1 className="text-3xl font-semibold tracking-tight text-foreground">{doc.title}</h1>

        <div
          role="note"
          className="flex items-start gap-3 rounded-md border border-warning/40 bg-warning/10 p-4 text-xs text-warning"
        >
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
          <div className="space-y-1">
            <p className="font-semibold">Operator Review Required Before Production</p>
            <p className="text-text-secondary">
              This document is a template draft provided for local development and evaluation. Review and customize it with qualified legal counsel for your jurisdiction before production deployment.
            </p>
          </div>
        </div>

        <Card>
          <CardContent className="p-6 space-y-6">
            {doc.sections.map((section) => (
              <div key={section.heading} className="space-y-2">
                <h2 className="text-base font-semibold text-foreground">{section.heading}</h2>
                <p className="text-sm text-text-secondary leading-relaxed">{section.body}</p>
              </div>
            ))}
            <div className="border-t border-border pt-4 text-xs text-muted-foreground">
              Operator contact: {settings?.support_email ?? 'support@example.com'}
            </div>
          </CardContent>
        </Card>
      </div>
    </section>
  )
}
