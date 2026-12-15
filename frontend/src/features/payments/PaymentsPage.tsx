import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { ArrowRight, Receipt } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest } from '@/lib/api'
import { formatDateTime, formatUSDT } from '@/lib/format'
import type { Invoice } from '@/types/api'

export default function PaymentsPage() {
  const invoicesQuery = useQuery<Invoice[]>({
    queryKey: ['payments'],
    queryFn: () => apiRequest<Invoice[]>('/api/v1/payments'),
  })

  return (
    <div className="space-y-6">
      <PageHeader
        title="Payments"
        description="Your USDT subscription invoices and verification status."
        breadcrumbs={[{ label: 'Overview', to: '/app' }, { label: 'Payments' }]}
        actions={
          <Button asChild variant="outline">
            <Link to="/app/subscription">Buy or renew plan</Link>
          </Button>
        }
      />

      {invoicesQuery.isLoading ? (
        <Card>
          <CardContent className="p-6 space-y-3">
            <Skeleton className="h-10 w-full" />
            <Skeleton className="h-12 w-full" />
            <Skeleton className="h-12 w-full" />
          </CardContent>
        </Card>
      ) : invoicesQuery.isError ? (
        <ErrorState
          message={invoicesQuery.error instanceof Error ? invoicesQuery.error.message : 'Unable to load payment history.'}
          onRetry={() => invoicesQuery.refetch()}
        />
      ) : (invoicesQuery.data?.length ?? 0) === 0 ? (
        <EmptyState
          icon={Receipt}
          title="No invoices yet"
          description="Select a subscription plan to create your first USDT checkout invoice."
          action={
            <Button asChild>
              <Link to="/app/subscription">Choose a plan</Link>
            </Button>
          }
        />
      ) : (
        <>
          <Card className="hidden md:block">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Invoice ID</TableHead>
                  <TableHead>Subscription</TableHead>
                  <TableHead>Network</TableHead>
                  <TableHead className="text-right">Amount</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Date</TableHead>
                  <TableHead className="text-right">Action</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {invoicesQuery.data?.map((inv) => (
                  <TableRow key={inv.id}>
                    <TableCell className="font-mono text-xs text-muted-foreground">{inv.id.slice(0, 8)}…</TableCell>
                    <TableCell className="font-medium text-foreground">{inv.plan_snapshot?.name ?? 'Plan'}</TableCell>
                    <TableCell className="uppercase text-xs text-text-secondary">{inv.network} TRC20</TableCell>
                    <TableCell className="text-right font-medium tabular-nums">
                      {formatUSDT(inv.amount_micro)} USDT
                    </TableCell>
                    <TableCell>
                      <StatusBadge status={inv.status} />
                    </TableCell>
                    <TableCell className="text-muted-foreground">{formatDateTime(inv.created_at)}</TableCell>
                    <TableCell className="text-right">
                      <Button asChild variant="ghost" size="sm">
                        <Link to={`/app/payments/${inv.id}`}>
                          Open
                          <ArrowRight className="h-3.5 w-3.5" aria-hidden="true" />
                        </Link>
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Card>

          <div className="space-y-3 md:hidden">
            {invoicesQuery.data?.map((inv) => (
              <Card key={inv.id}>
                <CardContent className="p-4 space-y-2.5">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <p className="font-medium text-foreground">{inv.plan_snapshot?.name ?? 'Plan'}</p>
                      <p className="font-mono text-xs text-muted-foreground">{inv.id.slice(0, 8)}…</p>
                    </div>
                    <StatusBadge status={inv.status} />
                  </div>
                  <div className="flex items-center justify-between text-xs text-muted-foreground pt-2 border-t border-border">
                    <span className="font-semibold tabular-nums text-foreground">
                      {formatUSDT(inv.amount_micro)} USDT · {inv.network.toUpperCase()}
                    </span>
                    <Button asChild variant="outline" size="sm">
                      <Link to={`/app/payments/${inv.id}`}>Details</Link>
                    </Button>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </>
      )}
    </div>
  )
}
