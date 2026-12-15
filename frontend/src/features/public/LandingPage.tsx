import { Link } from 'react-router-dom'
import { ArrowRight, BarChart3, CheckCircle2, Globe, ShieldCheck, Wallet } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { usePublicSettings } from '@/hooks/use-public-settings'

const FEATURES = [
  {
    icon: Globe,
    title: 'Two-Input Campaign Setup',
    description: 'Connect your website URL and destination URL in seconds. Generate signed PHP integration credentials automatically.',
  },
  {
    icon: ShieldCheck,
    title: 'Fail-Safe Transparent Routing',
    description: 'Every eligible visitor goes to your destination uniformly. If a campaign pauses or expires, your original website continues serving.',
  },
  {
    icon: BarChart3,
    title: 'Privacy-Conscious Analytics',
    description: 'Track daily and hourly visits, destination redirects, country, device, and browser trends without storing raw IP addresses.',
  },
  {
    icon: Wallet,
    title: 'Automated USDT Billing',
    description: 'Subscriptions settle in USDT on TRON TRC20 with automatic confirmation tracking, quota enforcement, and invoice history.',
  },
]

export default function LandingPage() {
  const { data: settings } = usePublicSettings()
  const appName = settings?.app_name || 'Ad Traffic Monitor'

  return (
    <div>
      <section className="border-b border-border py-16 sm:py-24">
        <div className="mx-auto max-w-6xl px-4 sm:px-6">
          <div className="max-w-3xl space-y-6">
            <div className="inline-flex items-center gap-2 rounded-sm border border-border bg-card px-3 py-1 text-xs font-medium text-text-secondary">
              <CheckCircle2 className="h-3.5 w-3.5 text-success" aria-hidden="true" />
              <span>Self-hosted campaign routing & USDT billing</span>
            </div>
            <h1 className="text-3xl font-semibold tracking-tight text-foreground sm:text-5xl sm:leading-[1.12]">
              Simple campaign management with transparent routing and privacy-first analytics.
            </h1>
            <p className="text-base text-text-secondary sm:text-lg max-w-2xl leading-relaxed">
              {appName} lets you connect customer-hosted websites to destinations, enforce subscription capacity automatically, and verify USDT TRC20 payments without manual reconciliation.
            </p>
            <div className="flex flex-wrap items-center gap-3 pt-2">
              <Button asChild size="lg">
                <Link to="/register">
                  Create account
                  <ArrowRight className="h-4 w-4" aria-hidden="true" />
                </Link>
              </Button>
              <Button asChild variant="outline" size="lg">
                <Link to="/pricing">View pricing</Link>
              </Button>
            </div>
          </div>
        </div>
      </section>

      <section className="py-16 sm:py-20">
        <div className="mx-auto max-w-6xl px-4 sm:px-6 space-y-10">
          <div className="max-w-2xl space-y-2">
            <h2 className="text-2xl font-semibold tracking-tight text-foreground">Built for reliability and clarity</h2>
            <p className="text-sm text-muted-foreground">
              Focused operational tooling for customers and centralized controls for platform administrators.
            </p>
          </div>
          <div className="grid gap-5 sm:grid-cols-2">
            {FEATURES.map((f) => {
              const Icon = f.icon
              return (
                <Card key={f.title}>
                  <CardContent className="p-6 space-y-3">
                    <div className="flex h-10 w-10 items-center justify-center rounded-md border border-border bg-primary-muted text-primary">
                      <Icon className="h-5 w-5" aria-hidden="true" />
                    </div>
                    <h3 className="text-base font-medium text-foreground">{f.title}</h3>
                    <p className="text-[13px] text-text-secondary leading-relaxed">{f.description}</p>
                  </CardContent>
                </Card>
              )
            })}
          </div>
        </div>
      </section>
    </div>
  )
}
