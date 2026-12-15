import { useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { Check, CreditCard } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { apiRequest } from '@/lib/api'
import { formatLimit, formatUSDT } from '@/lib/format'
import { useAuth } from '@/hooks/use-auth'
import type { Plan, PlanDuration } from '@/types/api'
import { cn } from '@/lib/utils'

const DURATIONS: { value: PlanDuration; label: string }[] = [
  { value: 'daily', label: 'Daily' },
  { value: 'weekly', label: 'Weekly' },
  { value: 'monthly', label: 'Monthly' },
]

export default function PricingPage() {
  const { user } = useAuth()
  const [duration, setDuration] = useState<PlanDuration>('monthly')

  const plansQuery = useQuery<Plan[]>({
    queryKey: ['plans', 'public'],
    queryFn: () => apiRequest<Plan[]>('/api/v1/plans'),
  })

  const filtered = useMemo(
    () => (plansQuery.data ?? []).filter((p) => p.duration === duration),
    [plansQuery.data, duration],
  )

  return (
    <section className="py-14 sm:py-20">
      <div className="mx-auto max-w-6xl px-4 sm:px-6 space-y-10">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
          <div className="space-y-2 max-w-2xl">
            <h1 className="text-3xl font-semibold tracking-tight text-foreground">Subscription Pricing</h1>
            <p className="text-sm text-text-secondary">
              Choose a billing cycle and campaign limit. All plans settle in USDT (TRON TRC20).
            </p>
          </div>
          <div
            role="tablist"
            aria-label="Billing duration"
            className="inline-flex rounded-md border border-border bg-elevated p-1 self-start"
          >
            {DURATIONS.map((d) => (
              <button
                key={d.value}
                type="button"
                role="tab"
                aria-selected={duration === d.value}
                onClick={() => setDuration(d.value)}
                className={cn(
                  'rounded-sm px-3.5 py-1.5 text-xs font-medium transition-colors',
                  duration === d.value ? 'bg-card text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground',
                )}
              >
                {d.label}
              </button>
            ))}
          </div>
        </div>

        {plansQuery.isLoading ? (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <Skeleton className="h-60" />
            <Skeleton className="h-60" />
            <Skeleton className="h-60" />
            <Skeleton className="h-60" />
          </div>
        ) : plansQuery.isError ? (
          <ErrorState
            message={plansQuery.error instanceof Error ? plansQuery.error.message : 'Unable to load pricing.'}
            onRetry={() => plansQuery.refetch()}
          />
        ) : filtered.length === 0 ? (
          <EmptyState
            icon={CreditCard}
            title="No plans currently published for this duration"
            description="Plans are managed by the platform administrator. Check another billing duration or contact support."
          />
        ) : (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
            {filtered.map((plan) => (
              <Card key={plan.id} className="flex flex-col justify-between">
                <CardHeader>
                  <CardTitle>{plan.display_name}</CardTitle>
                  <CardDescription className="capitalize">{plan.duration} access</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div className="flex items-baseline gap-1.5">
                    <span className="text-[28px] font-semibold tracking-tight tabular-nums text-foreground">
                      {formatUSDT(plan.price_micro)}
                    </span>
                    <span className="text-xs font-medium text-muted-foreground">USDT</span>
                  </div>
                  <ul className="space-y-2 text-xs text-text-secondary">
                    <li className="flex items-center gap-2">
                      <Check className="h-3.5 w-3.5 text-success shrink-0" aria-hidden="true" />
                      <span>{formatLimit(plan.campaign_limit)}</span>
                    </li>
                    <li className="flex items-center gap-2">
                      <Check className="h-3.5 w-3.5 text-success shrink-0" aria-hidden="true" />
                      <span>Automatic TRC20 confirmation</span>
                    </li>
                    <li className="flex items-center gap-2">
                      <Check className="h-3.5 w-3.5 text-success shrink-0" aria-hidden="true" />
                      <span>Fail-safe PHP integration</span>
                    </li>
                  </ul>
                </CardContent>
                <CardFooter>
                  <Button asChild className="w-full">
                    <Link to={user ? '/app/subscription' : '/register'}>
                      {user ? 'Select in dashboard' : 'Get started'}
                    </Link>
                  </Button>
                </CardFooter>
              </Card>
            ))}
          </div>
        )}
      </div>
    </section>
  )
}
