import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { CheckCircle2, Download, FlaskConical, Receipt, Search } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, apiRequestRaw, ApiError, type PaginatedResult } from '@/lib/api'
import { formatDateTime, formatUSDT } from '@/lib/format'
import { usePublicSettings } from '@/hooks/use-public-settings'
import type { Invoice } from '@/types/api'

const SIM_OUTCOMES = [
  { value: 'exact', label: 'Exact payment' },
  { value: 'confirming', label: 'Confirming (1 conf)' },
  { value: 'underpaid', label: 'Underpaid (50%)' },
  { value: 'overpaid', label: 'Overpaid (+1 micro)' },
  { value: 'late', label: 'Late (after expiry)' },
  { value: 'failed', label: 'Failed tx' },
  { value: 'fake_token', label: 'Fake token contract' },
]

export default function AdminPaymentsPage() {
  const queryClient = useQueryClient()
  const { data: settings } = usePublicSettings()
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')
  const [offset, setOffset] = useState(0)
  const [selectedId, setSelectedId] = useState<string | null>(null)

  const limit = 20
  const listQuery = useQuery<PaginatedResult<Invoice>>({
    queryKey: ['admin', 'payments', query, status, offset],
    queryFn: () => {
      const params = new URLSearchParams({ limit: String(limit), offset: String(offset) })
      if (query.trim()) params.set('q', query.trim())
      if (status) params.set('status', status)
      return apiRequestRaw<PaginatedResult<Invoice>>(`/api/v1/admin/payments?${params.toString()}`)
    },
  })

  const detailQuery = useQuery<Invoice>({
    queryKey: ['admin', 'payment', selectedId],
    queryFn: () => apiRequest<Invoice>(`/api/v1/admin/payments/${selectedId}`),
    enabled: Boolean(selectedId),
  })

  const simulateMutation = useMutation({
    mutationFn: ({ id, outcome }: { id: string; outcome: string }) =>
      apiRequest<Invoice>(`/api/v1/admin/payments/${id}/simulate`, {
        method: 'POST',
        body: JSON.stringify({ outcome }),
      }),
    onSuccess: (updated) => {
      queryClient.setQueryData(['admin', 'payment', updated.id], updated)
      queryClient.invalidateQueries({ queryKey: ['admin', 'payments'] })
      queryClient.invalidateQueries({ queryKey: ['admin', 'overview'] })
      toast.success(`Simulated transfer applied (${updated.status})`)
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Simulation failed'),
  })

  const reconcileMutation = useMutation({
    mutationFn: ({ id, transactionId }: { id: string; transactionId: string }) =>
      apiRequest<Invoice>(`/api/v1/admin/payments/${id}/reconcile`, {
        method: 'POST',
        body: JSON.stringify({ transaction_id: transactionId }),
      }),
    onSuccess: (updated) => {
      queryClient.setQueryData(['admin', 'payment', updated.id], updated)
      queryClient.invalidateQueries({ queryKey: ['admin', 'payments'] })
      queryClient.invalidateQueries({ queryKey: ['admin', 'overview'] })
      toast.success('Invoice reconciled')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to reconcile'),
  })

  const exportUrl = `/api/v1/admin/payments/export?q=${encodeURIComponent(query)}&status=${encodeURIComponent(status)}`
  const items = listQuery.data?.data ?? []
  const total = listQuery.data?.total ?? 0

  return (
    <div className="space-y-6">
      <PageHeader
        title="Payments"
        description="Inspect USDT invoices, verify transactions, reconcile exceptional payments, or export records."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'Payments' }]}
        actions={
          <Button asChild variant="outline" size="sm">
            <a href={exportUrl} download="payments.csv">
              <Download className="h-3.5 w-3.5" aria-hidden="true" />
              Export CSV
            </a>
          </Button>
        }
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="relative w-full sm:max-w-xs">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          <Input
            value={query}
            onChange={(e) => { setQuery(e.target.value); setOffset(0) }}
            placeholder="Search invoice ID or address..."
            className="pl-9"
          />
        </div>
        <div className="flex flex-wrap gap-1.5">
          {['', 'pending', 'confirming', 'underpaid', 'confirmed', 'overpaid', 'manual_review', 'expired'].map((s) => (
            <Button
              key={s || 'all'}
              size="sm"
              variant={status === s ? 'default' : 'outline'}
              onClick={() => { setStatus(s); setOffset(0) }}
              className="capitalize"
            >
              {s ? s.replace(/_/g, ' ') : 'All'}
            </Button>
          ))}
        </div>
      </div>

      {listQuery.isLoading ? (
        <Card><CardContent className="p-6 space-y-3"><Skeleton className="h-12 w-full" /><Skeleton className="h-12 w-full" /></CardContent></Card>
      ) : listQuery.isError ? (
        <ErrorState message={listQuery.error.message} onRetry={() => listQuery.refetch()} />
      ) : items.length === 0 ? (
        <EmptyState icon={Receipt} title="No invoices found" description="No payment invoices match your current filter." />
      ) : (
        <Card>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Invoice</TableHead>
                <TableHead>Plan</TableHead>
                <TableHead>Deposit Address</TableHead>
                <TableHead className="text-right">Expected</TableHead>
                <TableHead className="text-right">Received</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Inspect</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((inv) => (
                <TableRow key={inv.id}>
                  <TableCell className="font-mono text-xs text-muted-foreground">{inv.id.slice(0, 8)}…</TableCell>
                  <TableCell className="font-medium text-foreground">{inv.plan_snapshot?.name ?? 'Plan'}</TableCell>
                  <TableCell className="max-w-[160px] truncate font-mono text-xs text-text-secondary">{inv.deposit_address}</TableCell>
                  <TableCell className="text-right tabular-nums">{formatUSDT(inv.amount_micro)}</TableCell>
                  <TableCell className="text-right tabular-nums">{formatUSDT(inv.received_micro)}</TableCell>
                  <TableCell><StatusBadge status={inv.status} /></TableCell>
                  <TableCell className="text-xs text-muted-foreground">{formatDateTime(inv.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <Button variant="outline" size="sm" onClick={() => setSelectedId(inv.id)}>
                      Inspect
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <div className="flex items-center justify-between border-t border-border px-4 py-3 text-xs text-muted-foreground">
            <span>Showing {offset + 1}–{Math.min(offset + limit, total)} of {total}</span>
            <div className="flex gap-2">
              <Button variant="outline" size="sm" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - limit))}>
                Previous
              </Button>
              <Button variant="outline" size="sm" disabled={offset + limit >= total} onClick={() => setOffset(offset + limit)}>
                Next
              </Button>
            </div>
          </div>
        </Card>
      )}

      <Dialog open={Boolean(selectedId)} onOpenChange={(open) => { if (!open) setSelectedId(null) }}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>Invoice Verification Details</DialogTitle>
            <DialogDescription className="font-mono text-xs">{selectedId}</DialogDescription>
          </DialogHeader>
          {detailQuery.isLoading || !detailQuery.data ? (
            <Skeleton className="h-44 w-full" />
          ) : (
            <div className="space-y-5 text-sm">
              <div className="grid gap-3 sm:grid-cols-3 rounded-md border border-border bg-elevated/40 p-3.5 text-xs">
                <div>
                  <span className="text-muted-foreground">Status</span>
                  <div className="mt-1"><StatusBadge status={detailQuery.data.status} /></div>
                </div>
                <div>
                  <span className="text-muted-foreground">Expected / Received</span>
                  <div className="mt-1 font-semibold tabular-nums">
                    {formatUSDT(detailQuery.data.amount_micro)} / {formatUSDT(detailQuery.data.received_micro)} USDT
                  </div>
                </div>
                <div>
                  <span className="text-muted-foreground">Deposit Address</span>
                  <div className="mt-1 truncate font-mono">{detailQuery.data.deposit_address}</div>
                </div>
              </div>

              <div className="space-y-2">
                <h4 className="text-xs font-medium text-muted-foreground">Stored Blockchain Transfers</h4>
                {(detailQuery.data.transactions?.length ?? 0) === 0 ? (
                  <p className="text-xs text-muted-foreground">No transfers recorded for this invoice.</p>
                ) : (
                  <div className="space-y-2">
                    {detailQuery.data.transactions?.map((tx) => (
                      <div key={tx.id} className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-border p-3 text-xs">
                        <div className="min-w-0 space-y-0.5">
                          <div className="font-mono text-foreground truncate">{tx.tx_id}</div>
                          <div className="text-muted-foreground">
                            {formatUSDT(tx.amount_micro)} USDT · {tx.confirmations} conf · {tx.success ? 'Success' : 'Failed'}
                          </div>
                        </div>
                        <Button
                          size="sm"
                          variant="outline"
                          loading={reconcileMutation.isPending}
                          onClick={() => reconcileMutation.mutate({ id: detailQuery.data.id, transactionId: tx.id })}
                        >
                          <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />
                          Reconcile
                        </Button>
                      </div>
                    ))}
                  </div>
                )}
              </div>

              {settings?.payment_provider === 'simulated' && (
                <div className="rounded-md border border-warning/30 bg-warning/10 p-4 space-y-2.5">
                  <div className="flex items-center gap-2 text-xs font-semibold text-warning">
                    <FlaskConical className="h-4 w-4" aria-hidden="true" />
                    Development Simulation Controls
                  </div>
                  <p className="text-xs text-text-secondary">
                    Insert a deterministic mock transfer event and run the verification pipeline. Unavailable in production.
                  </p>
                  <div className="flex flex-wrap gap-2">
                    {SIM_OUTCOMES.map((o) => (
                      <Button
                        key={o.value}
                        size="sm"
                        variant="outline"
                        disabled={simulateMutation.isPending}
                        onClick={() => simulateMutation.mutate({ id: detailQuery.data.id, outcome: o.value })}
                      >
                        {o.label}
                      </Button>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}
