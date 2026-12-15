import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import {
  Activity,
  CreditCard,
  Database,
  Globe,
  Receipt,
  Server,
  Users,
} from 'lucide-react'
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatCard } from '@/components/stat-card'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest } from '@/lib/api'
import { formatDateTime, formatUSDT } from '@/lib/format'
import type { AdminOverview } from '@/types/api'

export default function AdminOverviewPage() {
  const overviewQuery = useQuery<AdminOverview>({
    queryKey: ['admin', 'overview'],
    queryFn: () => apiRequest<AdminOverview>('/api/v1/admin/overview'),
  })

  if (overviewQuery.isError) {
    return (
      <div className="space-y-6">
        <PageHeader title="Administrator Overview" />
        <ErrorState
          message={overviewQuery.error instanceof Error ? overviewQuery.error.message : 'Unable to load admin overview.'}
          onRetry={() => overviewQuery.refetch()}
        />
      </div>
    )
  }

  const data = overviewQuery.data
  const loading = overviewQuery.isLoading

  const distData = Object.entries(data?.subscription_distribution ?? {}).map(([status, count]) => ({
    status,
    count,
  }))

  return (
    <div className="space-y-6">
      <PageHeader
        title="Administrator Overview"
        description="Platform-wide users, subscriptions, confirmed USDT revenue, and worker health."
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
        <StatCard label="Total Users" value={(data?.users ?? 0).toLocaleString('en-US')} icon={Users} loading={loading} />
        <StatCard
          label="Active Subscribers"
          value={(data?.active_subscribers ?? 0).toLocaleString('en-US')}
          icon={CreditCard}
          loading={loading}
        />
        <StatCard label="Total Campaigns" value={(data?.campaigns ?? 0).toLocaleString('en-US')} icon={Globe} loading={loading} />
        <StatCard
          label="Confirmed Revenue"
          value={`${data?.confirmed_revenue ?? '0.00'} USDT`}
          icon={Receipt}
          loading={loading}
        />
        <StatCard
          label="Pending Payments"
          value={(data?.pending_payments ?? 0).toLocaleString('en-US')}
          icon={Activity}
          loading={loading}
        />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Subscription Distribution</CardTitle>
            <CardDescription>Subscriptions grouped by lifecycle status.</CardDescription>
          </CardHeader>
          <CardContent>
            {loading ? (
              <Skeleton className="h-56 w-full" />
            ) : distData.length === 0 ? (
              <p className="py-12 text-center text-xs text-muted-foreground">No subscriptions recorded yet.</p>
            ) : (
              <div className="h-56 w-full">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={distData} margin={{ top: 8, right: 12, left: 0, bottom: 0 }}>
                    <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" vertical={false} />
                    <XAxis dataKey="status" tick={{ fontSize: 12, fill: 'var(--muted-foreground)' }} tickLine={false} axisLine={false} />
                    <YAxis tick={{ fontSize: 12, fill: 'var(--muted-foreground)' }} tickLine={false} axisLine={false} allowDecimals={false} />
                    <Tooltip
                      contentStyle={{
                        backgroundColor: 'var(--popover)',
                        borderColor: 'var(--border)',
                        borderRadius: '8px',
                        fontSize: '12px',
                        color: 'var(--popover-foreground)',
                      }}
                    />
                    <Bar dataKey="count" name="Subscriptions" fill="var(--primary)" radius={[6, 6, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between gap-2">
            <div>
              <CardTitle>System Health</CardTitle>
              <CardDescription>Core dependencies and background worker status.</CardDescription>
            </div>
            <Button asChild variant="outline" size="sm">
              <Link to="/admin/logs">View logs & jobs</Link>
            </Button>
          </CardHeader>
          <CardContent className="space-y-3 text-sm">
            {loading ? (
              <Skeleton className="h-36 w-full" />
            ) : (
              <>
                <div className="flex items-center justify-between rounded-md border border-border bg-elevated/40 px-3.5 py-2.5">
                  <span className="flex items-center gap-2 text-text-secondary">
                    <Database className="h-4 w-4 text-muted-foreground" aria-hidden="true" />
                    PostgreSQL
                  </span>
                  <StatusBadge
                    status={data?.health.database ? 'active' : 'failed'}
                    label={data?.health.database ? 'Connected' : 'Unavailable'}
                  />
                </div>
                <div className="flex items-center justify-between rounded-md border border-border bg-elevated/40 px-3.5 py-2.5">
                  <span className="flex items-center gap-2 text-text-secondary">
                    <Server className="h-4 w-4 text-muted-foreground" aria-hidden="true" />
                    Redis
                  </span>
                  <StatusBadge
                    status={data?.health.redis ? 'active' : 'failed'}
                    label={data?.health.redis ? 'Connected' : 'Unavailable'}
                  />
                </div>
                <div className="flex items-center justify-between rounded-md border border-border bg-elevated/40 px-3.5 py-2.5 text-xs">
                  <span className="text-muted-foreground">Worker heartbeat</span>
                  <span className="font-mono text-foreground">
                    {data?.health.worker_heartbeat ? data.health.worker_heartbeat.replace(/"/g, '') : 'Not yet recorded'}
                  </span>
                </div>
              </>
            )}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader className="flex flex-row items-center justify-between gap-2">
          <div>
            <CardTitle>Recent Invoices</CardTitle>
            <CardDescription>Latest customer payment invoices.</CardDescription>
          </div>
          <Button asChild variant="ghost" size="sm">
            <Link to="/admin/payments">All payments</Link>
          </Button>
        </CardHeader>
        <CardContent>
          {loading ? (
            <Skeleton className="h-40 w-full" />
          ) : (data?.recent_invoices?.length ?? 0) === 0 ? (
            <p className="py-6 text-center text-xs text-muted-foreground">No invoices created yet.</p>
          ) : (
            <div className="divide-y divide-border">
              {data?.recent_invoices.map((inv) => (
                <div key={inv.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm">
                  <div className="space-y-0.5">
                    <div className="flex items-center gap-2">
                      <span className="font-medium text-foreground">{inv.plan_snapshot?.name ?? 'Subscription'}</span>
                      <StatusBadge status={inv.status} />
                    </div>
                    <p className="font-mono text-xs text-muted-foreground">{inv.deposit_address}</p>
                  </div>
                  <div className="text-right">
                    <div className="font-semibold tabular-nums text-foreground">{formatUSDT(inv.amount_micro)} USDT</div>
                    <div className="text-xs text-muted-foreground">{formatDateTime(inv.created_at)}</div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
