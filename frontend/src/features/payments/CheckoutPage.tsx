import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router-dom'
import { toast } from 'sonner'
import { AlertTriangle, CheckCircle2, Copy, ExternalLink, RefreshCw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Progress } from '@/components/ui/progress'
import { Skeleton } from '@/components/ui/skeleton'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { QrCodeSvg } from '@/components/qr-code'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest } from '@/lib/api'
import {
  formatCountdown,
  formatDateTime,
  formatLimit,
  formatUSDT,
  tronExplorerTxUrl,
} from '@/lib/format'
import { usePublicSettings } from '@/hooks/use-public-settings'
import type { Invoice } from '@/types/api'

const OPEN_STATUSES = new Set(['pending', 'detected', 'confirming', 'underpaid'])

const STATUS_LABELS: Record<string, string> = {
  pending: 'Awaiting payment',
  detected: 'Payment detected',
  confirming: 'Confirming on network',
  confirmed: 'Confirmed',
  overpaid: 'Confirmed (overpaid)',
  underpaid: 'Underpaid — remaining balance required',
  expired: 'Expired',
  failed: 'Failed',
  manual_review: 'Pending manual review',
  cancelled: 'Cancelled',
}

export default function CheckoutPage() {
  const { id = '' } = useParams()
  const { data: settings } = usePublicSettings()
  const [nowMs, setNowMs] = useState(() => Date.now())

  const invoiceQuery = useQuery<Invoice>({
    queryKey: ['payment', id],
    queryFn: () => apiRequest<Invoice>(`/api/v1/payments/${id}/status`),
    enabled: Boolean(id),
    refetchInterval: (query) => {
      const status = query.state.data?.status
      return status && OPEN_STATUSES.has(status) ? 4000 : false
    },
  })

  useEffect(() => {
    const timer = window.setInterval(() => setNowMs(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [])

  const copyValue = async (text: string, label: string) => {
    await navigator.clipboard.writeText(text)
    toast.success(`${label} copied`)
  }

  if (invoiceQuery.isLoading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-12 w-64" />
        <Skeleton className="h-80 w-full" />
      </div>
    )
  }

  if (invoiceQuery.isError || !invoiceQuery.data) {
    return (
      <ErrorState
        title="Invoice not found"
        message={invoiceQuery.error instanceof Error ? invoiceQuery.error.message : 'Unable to load invoice.'}
        onRetry={() => invoiceQuery.refetch()}
      />
    )
  }

  const invoice = invoiceQuery.data
  const requiredConfirmations = settings?.confirmation_policy ?? 19
  const maxConf = Math.max(0, ...(invoice.transactions ?? []).map((t) => t.confirmations))
  const isConfirmed = invoice.status === 'confirmed' || invoice.status === 'overpaid'
  const confProgress = isConfirmed ? 100 : Math.min(100, Math.round((maxConf / requiredConfirmations) * 100))
  const remainingMicro = Math.max(0, invoice.amount_micro - invoice.received_micro)

  return (
    <div className="space-y-6">
      <PageHeader
        title="USDT Checkout"
        description={`Invoice ${invoice.id}`}
        breadcrumbs={[
          { label: 'Overview', to: '/app' },
          { label: 'Payments', to: '/app/payments' },
          { label: 'Checkout' },
        ]}
        actions={
          <div className="flex items-center gap-2">
            <StatusBadge status={invoice.status} label={STATUS_LABELS[invoice.status] ?? invoice.status} />
            <Button type="button" variant="outline" size="sm" onClick={() => invoiceQuery.refetch()}>
              <RefreshCw className="h-3.5 w-3.5" aria-hidden="true" />
              Refresh
            </Button>
          </div>
        }
      />

      {settings?.payment_provider === 'simulated' && (
        <div className="rounded-md border border-warning/30 bg-warning/10 px-4 py-3 text-xs text-warning">
          Development mode is using the deterministic simulated payment provider. No real cryptocurrency transfer is needed.
        </div>
      )}

      {isConfirmed && (
        <Card className="border-success/40 bg-success/5">
          <CardContent className="flex flex-col gap-3 p-5 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex items-start gap-3">
              <CheckCircle2 className="mt-0.5 h-5 w-5 text-success shrink-0" aria-hidden="true" />
              <div>
                <p className="text-sm font-semibold text-foreground">Payment verified and subscription active</p>
                <p className="text-xs text-muted-foreground">
                  Confirmed {formatDateTime(invoice.confirmed_at)}. Your subscription entitlements are ready.
                </p>
              </div>
            </div>
            <Button asChild size="sm">
              <Link to="/app/campaigns">Go to campaigns</Link>
            </Button>
          </CardContent>
        </Card>
      )}

      <div className="grid gap-6 lg:grid-cols-[1.2fr_0.8fr]">
        {/* Deposit Instructions */}
        <Card>
          <CardHeader>
            <CardTitle>Send USDT ({invoice.network.toUpperCase()} TRC20)</CardTitle>
            <CardDescription>
              Send the exact amount below to the assigned deposit address before the invoice expires.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-6">
            <div className="flex flex-col gap-6 sm:flex-row sm:items-center">
              <QrCodeSvg value={invoice.deposit_address} size={176} />
              <div className="min-w-0 flex-1 space-y-4">
                <div>
                  <span className="text-xs text-muted-foreground">Amount payable</span>
                  <div className="mt-1 flex items-center gap-2">
                    <span className="text-[28px] font-semibold tracking-tight tabular-nums text-foreground">
                      {formatUSDT(remainingMicro > 0 ? remainingMicro : invoice.amount_micro)} USDT
                    </span>
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={() =>
                        copyValue(formatUSDT(remainingMicro > 0 ? remainingMicro : invoice.amount_micro), 'Amount')
                      }
                    >
                      <Copy className="h-3.5 w-3.5" aria-hidden="true" />
                    </Button>
                  </div>
                  {invoice.received_micro > 0 && (
                    <p className="mt-1 text-xs text-muted-foreground tabular-nums">
                      Received: {formatUSDT(invoice.received_micro)} / {formatUSDT(invoice.amount_micro)} USDT
                    </p>
                  )}
                </div>

                <div>
                  <span className="text-xs text-muted-foreground">Deposit address ({invoice.network.toUpperCase()} TRC20)</span>
                  <div className="mt-1 flex items-center gap-2">
                    <code className="flex-1 truncate rounded-md border border-border bg-elevated px-3 py-2 font-mono text-xs text-foreground">
                      {invoice.deposit_address}
                    </code>
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={() => copyValue(invoice.deposit_address, 'Deposit address')}
                    >
                      <Copy className="h-3.5 w-3.5" aria-hidden="true" />
                      Copy
                    </Button>
                  </div>
                </div>
              </div>
            </div>

            <div className="space-y-2">
              <div className="flex items-center justify-between text-xs">
                <span className="text-muted-foreground">Confirmation progress</span>
                <span className="font-medium tabular-nums text-foreground">
                  {isConfirmed ? `${requiredConfirmations} / ${requiredConfirmations}` : `${maxConf} / ${requiredConfirmations}`} confirmations
                </span>
              </div>
              <Progress value={confProgress} aria-label="Blockchain confirmation progress" />
            </div>

            <div className="flex items-start gap-2.5 rounded-md border border-warning/30 bg-warning/10 p-3.5 text-xs text-warning">
              <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
              <div className="space-y-1">
                <p className="font-medium">Network warning</p>
                <p className="text-text-secondary">
                  Send only official USDT on the <strong>TRON (TRC20)</strong> network (contract{' '}
                  <code className="font-mono">{invoice.token_contract}</code>). Transfers on other networks or fake tokens cannot be credited.
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* Order & Timer Summary */}
        <div className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Invoice Summary</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3 text-sm">
              <div className="flex items-center justify-between border-b border-border pb-2.5">
                <span className="text-muted-foreground">Selected plan</span>
                <span className="font-medium text-foreground">{invoice.plan_snapshot?.name ?? 'Subscription'}</span>
              </div>
              <div className="flex items-center justify-between border-b border-border pb-2.5">
                <span className="text-muted-foreground">Campaign capacity</span>
                <span className="font-medium text-foreground">{formatLimit(invoice.plan_snapshot?.campaign_limit)}</span>
              </div>
              <div className="flex items-center justify-between border-b border-border pb-2.5">
                <span className="text-muted-foreground">Network</span>
                <span className="uppercase font-medium text-foreground">{invoice.network} TRC20</span>
              </div>
              <div className="flex items-center justify-between border-b border-border pb-2.5">
                <span className="text-muted-foreground">Expires in</span>
                <span className="font-mono font-semibold tabular-nums text-foreground">
                  {OPEN_STATUSES.has(invoice.status) ? formatCountdown(invoice.expires_at, nowMs) : '—'}
                </span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">Expiration deadline</span>
                <span className="text-xs text-muted-foreground">{formatDateTime(invoice.expires_at)}</span>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Detected Transactions</CardTitle>
              <CardDescription>Verified transfers allocated to this invoice.</CardDescription>
            </CardHeader>
            <CardContent>
              {(invoice.transactions?.length ?? 0) === 0 ? (
                <p className="text-xs text-muted-foreground">No transfers detected yet.</p>
              ) : (
                <div className="space-y-3">
                  {invoice.transactions?.map((tx) => {
                    const explorer = tronExplorerTxUrl(tx.tx_id)
                    return (
                      <div key={tx.id} className="rounded-md border border-border bg-elevated/40 p-3 text-xs space-y-1.5">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-semibold tabular-nums text-foreground">
                            {formatUSDT(tx.amount_micro)} USDT
                          </span>
                          <span className="tabular-nums text-muted-foreground">{tx.confirmations} conf</span>
                        </div>
                        <div className="flex items-center justify-between gap-2">
                          <code className="truncate font-mono text-[11px] text-muted-foreground">{tx.tx_id}</code>
                          {explorer && (
                            <a
                              href={explorer}
                              target="_blank"
                              rel="noreferrer"
                              className="inline-flex items-center gap-1 text-primary hover:underline shrink-0"
                            >
                              Explorer
                              <ExternalLink className="h-3 w-3" aria-hidden="true" />
                            </a>
                          )}
                        </div>
                      </div>
                    )
                  })}
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
