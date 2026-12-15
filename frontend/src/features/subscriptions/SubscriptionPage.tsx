import { useMemo, useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { toast } from 'sonner'
import { Check, Clock, CreditCard, Sparkles } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, ApiError } from '@/lib/api'
import { formatDate, formatDateTime, formatLimit, formatRemaining, formatUSDT } from '@/lib/format'
import type { Invoice, Plan, PlanDuration, Subscription } from '@/types/api'
import { cn } from '@/lib/utils'

const DURATIONS: { value: PlanDuration; label: string; hint: string }[] = [
  { value: 'daily', label: 'Daily', hint: '24 hours' },
  { value: 'weekly', label: 'Weekly', hint: '7 days' },
  { value: 'monthly', label: 'Monthly', hint: '30 days' },
]

export default function SubscriptionPage() {
  const navigate = useNavigate()
  const [duration, setDuration] = useState<PlanDuration>('monthly')
  const [checkingOutId, setCheckingOutId] = useState<string | null>(null)

  const plansQuery = useQuery<Plan[]>({
    queryKey: ['plans', 'public'],
    queryFn: () => apiRequest<Plan[]>('/api/v1/plans'),
  })

  const currentQuery = useQuery<Subscription | null>({
    queryKey: ['subscription', 'current'],
    queryFn: () => apiRequest<Subscription | null>('/api/v1/subscriptions/current'),
  })

  const historyQuery = useQuery<Subscription[]>({
    queryKey: ['subscription', 'history'],
    queryFn: () => apiRequest<Subscription[]>('/api/v1/subscriptions/history'),
  })

  const checkoutMutation = useMutation({
    mutationFn: (planId: string) =>
      apiRequest<Invoice>('/api/v1/subscriptions/checkout', {
        method: 'POST',
        body: JSON.stringify({ plan_id: planId }),
      }),
    onSuccess: (invoice) => {
      navigate(`/app/payments/${invoice.id}`)
    },
    onError: (err) => {
      toast.error(err instanceof ApiError ? err.message : 'Unable to start checkout')
    },
    onSettled: () => {
      setCheckingOutId(null)
    },
  })

  const filteredPlans = useMemo(() => {
    return (plansQuery.data ?? []).filter((p) => p.duration === duration)
  }, [plansQuery.data, duration])

  const sub = currentQuery.data

  return (
    <div className="space-y-6">
      <PageHeader
        title="Subscription"
        description="Select a plan duration and campaign capacity. Payments settle in USDT (TRON TRC20)."
        breadcrumbs={[{ label: 'Overview', to: '/app' }, { label: 'Subscription' }]}
      />

      {/* Current Subscription Summary */}
      <Card>
        <CardHeader className="pb-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <CardTitle>Current Subscription</CardTitle>
              <CardDescription>Your active entitlement and expiration schedule.</CardDescription>
            </div>
            {sub && <StatusBadge status={sub.status} />}
          </div>
        </CardHeader>
        <CardContent>
          {currentQuery.isLoading ? (
            <Skeleton className="h-16 w-full" />
          ) : !sub ? (
            <p className="text-sm text-muted-foreground">
              You do not have an active subscription yet. Choose a plan below to create a USDT invoice.
            </p>
          ) : (
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4 text-sm">
              <div>
                <div className="text-xs text-muted-foreground">Plan</div>
                <div className="mt-1 font-medium text-foreground">{sub.plan_name}</div>
              </div>
              <div>
                <div className="text-xs text-muted-foreground">Campaign Capacity</div>
                <div className="mt-1 font-medium text-foreground">{formatLimit(sub.campaign_limit)}</div>
              </div>
              <div>
                <div className="text-xs text-muted-foreground">Expires</div>
                <div className="mt-1 font-medium text-foreground">{formatDateTime(sub.expires_at)}</div>
              </div>
              <div>
                <div className="text-xs text-muted-foreground">Time Remaining</div>
                <div className="mt-1 font-medium tabular-nums text-foreground">{formatRemaining(sub.expires_at)}</div>
              </div>
            </div>
          )}

          {sub?.pending_plan_name && (
            <div className="mt-4 flex items-center gap-2 rounded-md border border-info/30 bg-info/10 px-3 py-2 text-xs text-info">
              <Clock className="h-4 w-4 shrink-0" aria-hidden="true" />
              <span>
                Scheduled change: <strong>{sub.pending_plan_name}</strong> ({formatLimit(sub.pending_campaign_limit)}) starts on{' '}
                {formatDateTime(sub.pending_starts_at)}.
              </span>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Segmented Duration Control */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-lg font-semibold text-foreground">Available Plans</h2>
          <p className="text-xs text-muted-foreground">
            Upgrades apply immediately. Renewals extend your current expiration date.
          </p>
        </div>
        <div
          role="tablist"
          aria-label="Billing duration"
          className="inline-flex rounded-md border border-border bg-elevated p-1 self-start"
        >
          {DURATIONS.map((item) => (
            <button
              key={item.value}
              type="button"
              role="tab"
              aria-selected={duration === item.value}
              onClick={() => setDuration(item.value)}
              className={cn(
                'rounded-sm px-3.5 py-1.5 text-xs font-medium transition-colors',
                duration === item.value
                  ? 'bg-card text-foreground shadow-xs'
                  : 'text-muted-foreground hover:text-foreground',
              )}
            >
              {item.label}
            </button>
          ))}
        </div>
      </div>

      {plansQuery.isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <Skeleton className="h-56" />
          <Skeleton className="h-56" />
          <Skeleton className="h-56" />
          <Skeleton className="h-56" />
        </div>
      ) : plansQuery.isError ? (
        <ErrorState
          message={plansQuery.error instanceof Error ? plansQuery.error.message : 'Unable to load plans.'}
          onRetry={() => plansQuery.refetch()}
        />
      ) : filteredPlans.length === 0 ? (
        <EmptyState
          icon={CreditCard}
          title="No plans enabled for this duration"
          description="An administrator has not enabled plans for this billing cycle yet. Try another duration or check back later."
        />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {filteredPlans.map((plan) => {
            const isCurrent = sub?.status === 'active' && sub.plan_id === plan.id
            const busy = checkingOutId === plan.id && checkoutMutation.isPending
            return (
              <Card
                key={plan.id}
                className={cn('flex flex-col justify-between', isCurrent && 'border-primary/60')}
              >
                <CardHeader>
                  <div className="flex items-center justify-between gap-2">
                    <CardTitle className="text-base">{plan.display_name}</CardTitle>
                    {plan.campaign_limit === null && (
                      <Sparkles className="h-4 w-4 text-primary shrink-0" aria-hidden="true" />
                    )}
                  </div>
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
                      <span>Transparent PHP integration</span>
                    </li>
                    <li className="flex items-center gap-2">
                      <Check className="h-3.5 w-3.5 text-success shrink-0" aria-hidden="true" />
                      <span>Hourly & daily analytics</span>
                    </li>
                  </ul>
                </CardContent>
                <CardFooter>
                  <Button
                    type="button"
                    className="w-full"
                    variant={isCurrent ? 'secondary' : 'default'}
                    loading={busy}
                    disabled={plan.price_micro <= 0}
                    onClick={() => {
                      setCheckingOutId(plan.id)
                      checkoutMutation.mutate(plan.id)
                    }}
                  >
                    {plan.price_micro <= 0 ? 'Contact admin' : isCurrent ? 'Renew plan' : 'Select plan'}
                  </Button>
                </CardFooter>
              </Card>
            )
          })}
        </div>
      )}

      {/* Subscription History */}
      {(historyQuery.data?.length ?? 0) > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>Subscription History</CardTitle>
          </CardHeader>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Plan</TableHead>
                <TableHead>Capacity</TableHead>
                <TableHead>Source</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Expires</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {historyQuery.data?.map((item) => (
                <TableRow key={item.id}>
                  <TableCell className="font-medium text-foreground">{item.plan_name}</TableCell>
                  <TableCell>{formatLimit(item.campaign_limit)}</TableCell>
                  <TableCell className="capitalize text-muted-foreground">{item.source}</TableCell>
                  <TableCell>
                    <StatusBadge status={item.status} />
                  </TableCell>
                  <TableCell className="text-muted-foreground">{formatDate(item.expires_at)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Card>
      )}
    </div>
  )
}
