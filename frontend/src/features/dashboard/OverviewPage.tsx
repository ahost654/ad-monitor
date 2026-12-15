import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import {
  Activity,
  ArrowRight,
  CreditCard,
  Globe,
  Megaphone,
  Plus,
  TrendingUp,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatCard } from '@/components/stat-card'
import { StatusBadge } from '@/components/status-badge'
import { CreateCampaignDialog } from '@/features/campaigns/CreateCampaignDialog'
import { apiRequest } from '@/lib/api'
import { formatDate, formatLimit, formatRemaining } from '@/lib/format'
import type { CustomerOverview } from '@/types/api'

export default function OverviewPage() {
  const queryClient = useQueryClient()
  const [createOpen, setCreateOpen] = useState(false)

  const overviewQuery = useQuery<CustomerOverview>({
    queryKey: ['dashboard'],
    queryFn: () => apiRequest<CustomerOverview>('/api/v1/dashboard'),
  })

  if (overviewQuery.isError) {
    return (
      <div className="space-y-6">
        <PageHeader title="Overview" />
        <ErrorState
          message={overviewQuery.error instanceof Error ? overviewQuery.error.message : 'Unable to load dashboard.'}
          onRetry={() => overviewQuery.refetch()}
        />
      </div>
    )
  }

  const data = overviewQuery.data
  const sub = data?.subscription
  const loading = overviewQuery.isLoading

  const capacityText = !sub
    ? 'No plan'
    : data?.capacity === null
      ? 'Unlimited'
      : `${data?.remaining ?? 0} of ${data?.capacity ?? 0} left`

  return (
    <div className="space-y-6">
      <PageHeader
        title="Overview"
        description="Monitor your subscription capacity, active campaigns, and recent visits."
        actions={
          <Button onClick={() => setCreateOpen(true)}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            Create Campaign
          </Button>
        }
      />

      {/* Announcements */}
      {(data?.announcements?.length ?? 0) > 0 && (
        <Card className="border-info/30 bg-info/5">
          <CardContent className="flex items-start gap-3 p-4">
            <Megaphone className="mt-0.5 h-4 w-4 shrink-0 text-info" aria-hidden="true" />
            <div className="min-w-0 flex-1 space-y-1">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-sm font-medium text-foreground">{data!.announcements[0].title}</p>
                <span className="text-xs text-muted-foreground">{formatDate(data!.announcements[0].created_at)}</span>
              </div>
              <p className="text-[13px] text-text-secondary">{data!.announcements[0].body}</p>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Key Metrics */}
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard
          label="Current Subscription"
          value={sub ? sub.plan_name : 'Inactive'}
          hint={sub?.expires_at ? `Expires ${formatDate(sub.expires_at)} (${formatRemaining(sub.expires_at)})` : 'Choose a plan to start'}
          icon={CreditCard}
          loading={loading}
        />
        <StatCard
          label="Remaining Capacity"
          value={capacityText}
          hint={sub ? `Plan limit: ${formatLimit(sub.campaign_limit)}` : 'Subscription required'}
          icon={Activity}
          loading={loading}
        />
        <StatCard
          label="Campaigns"
          value={`${data?.campaigns_active ?? 0} / ${data?.campaigns_total ?? 0}`}
          hint="Active vs total campaigns"
          icon={Globe}
          loading={loading}
        />
        <StatCard
          label="Total Visits"
          value={(data?.visits ?? 0).toLocaleString('en-US')}
          hint="Aggregated across all campaigns"
          icon={TrendingUp}
          loading={loading}
        />
      </div>

      {/* Subscription CTA if none active */}
      {!loading && (!sub || sub.status !== 'active') && (
        <Card className="border-primary/30 bg-primary-muted/40">
          <CardContent className="flex flex-col gap-4 p-5 sm:flex-row sm:items-center sm:justify-between">
            <div className="space-y-1">
              <h2 className="text-base font-medium text-foreground">
                {sub ? 'Renew your subscription' : 'Activate a subscription'}
              </h2>
              <p className="text-[13px] text-text-secondary">
                Select a daily, weekly, or monthly plan to create campaigns and enable transparent routing.
              </p>
            </div>
            <Button asChild className="shrink-0">
              <Link to="/app/subscription">
                View plans
                <ArrowRight className="h-4 w-4" aria-hidden="true" />
              </Link>
            </Button>
          </CardContent>
        </Card>
      )}

      {/* Recent Campaigns */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between gap-2">
          <div>
            <CardTitle>Recent Campaigns</CardTitle>
            <CardDescription>Your latest connected websites and destinations.</CardDescription>
          </div>
          <Button asChild variant="ghost" size="sm">
            <Link to="/app/campaigns">
              View all
              <ArrowRight className="h-3.5 w-3.5" aria-hidden="true" />
            </Link>
          </Button>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="space-y-3">
              <Skeleton className="h-14 w-full" />
              <Skeleton className="h-14 w-full" />
              <Skeleton className="h-14 w-full" />
            </div>
          ) : (data?.recent_campaigns?.length ?? 0) === 0 ? (
            <EmptyState
              icon={Globe}
              title="No campaigns created"
              description="Create a campaign to connect your website and destination URL."
              action={
                <Button onClick={() => setCreateOpen(true)}>
                  <Plus className="h-4 w-4" aria-hidden="true" />
                  Create Campaign
                </Button>
              }
            />
          ) : (
            <div className="divide-y divide-border">
              {data!.recent_campaigns.map((camp) => (
                <div key={camp.id} className="flex flex-col gap-2 py-3.5 sm:flex-row sm:items-center sm:justify-between">
                  <div className="min-w-0 space-y-0.5">
                    <div className="flex items-center gap-2.5">
                      <Link to={`/app/campaigns/${camp.id}`} className="font-medium text-foreground hover:text-primary truncate">
                        {camp.name}
                      </Link>
                      <StatusBadge status={camp.status} />
                    </div>
                    <p className="truncate text-xs text-muted-foreground">
                      {camp.website_url} → {camp.destination_url}
                    </p>
                  </div>
                  <div className="flex items-center gap-4 text-xs text-muted-foreground shrink-0">
                    <span className="tabular-nums font-medium text-foreground">
                      {camp.visits.toLocaleString('en-US')} visits
                    </span>
                    <Button asChild variant="outline" size="sm">
                      <Link to={`/app/campaigns/${camp.id}`}>Inspect</Link>
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <CreateCampaignDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onCreated={() => {
          queryClient.invalidateQueries({ queryKey: ['dashboard'] })
          queryClient.invalidateQueries({ queryKey: ['campaigns'] })
        }}
      />
    </div>
  )
}
