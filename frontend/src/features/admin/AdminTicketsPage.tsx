import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { LifeBuoy, Search } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input, Label, Textarea } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, apiRequestRaw, ApiError, type PaginatedResult } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import type { SupportTicket } from '@/types/api'

export default function AdminTicketsPage() {
  const queryClient = useQueryClient()
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')
  const [selected, setSelected] = useState<SupportTicket | null>(null)
  const [nextStatus, setNextStatus] = useState<'open' | 'investigating' | 'resolved' | 'dismissed'>('investigating')
  const [adminNotes, setAdminNotes] = useState('')

  const ticketsQuery = useQuery<PaginatedResult<SupportTicket>>({
    queryKey: ['admin', 'tickets', query, status],
    queryFn: () => {
      const params = new URLSearchParams({ limit: '50', offset: '0' })
      if (query.trim()) params.set('q', query.trim())
      if (status) params.set('status', status)
      return apiRequestRaw<PaginatedResult<SupportTicket>>(`/api/v1/admin/support/tickets?${params.toString()}`)
    },
  })

  const updateMutation = useMutation({
    mutationFn: () =>
      apiRequest<SupportTicket>(`/api/v1/admin/support/tickets/${selected!.id}`, {
        method: 'PATCH',
        body: JSON.stringify({ status: nextStatus, admin_notes: adminNotes }),
      }),
    onSuccess: () => {
      setSelected(null)
      queryClient.invalidateQueries({ queryKey: ['admin', 'tickets'] })
      toast.success('Support ticket updated')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to update ticket'),
  })

  const openTicket = (t: SupportTicket) => {
    setSelected(t)
    setNextStatus(t.status)
    setAdminNotes(t.admin_notes ?? '')
  }

  const items = ticketsQuery.data?.data ?? []

  return (
    <div className="space-y-6">
      <PageHeader
        title="False-Positive Support Tickets"
        description="Review visitor appeals triggered by security rules and record resolutions."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'Support Tickets' }]}
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="relative w-full sm:max-w-xs">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          <Input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search reference, email, subject..."
            className="pl-9"
          />
        </div>
        <div className="flex flex-wrap gap-1.5">
          {['', 'open', 'investigating', 'resolved', 'dismissed'].map((s) => (
            <Button
              key={s || 'all'}
              size="sm"
              variant={status === s ? 'default' : 'outline'}
              onClick={() => setStatus(s)}
              className="capitalize"
            >
              {s || 'All'}
            </Button>
          ))}
        </div>
      </div>

      {ticketsQuery.isLoading ? (
        <Card><CardContent className="p-6 space-y-3"><Skeleton className="h-10 w-full" /><Skeleton className="h-12 w-full" /></CardContent></Card>
      ) : ticketsQuery.isError ? (
        <ErrorState message={ticketsQuery.error.message} onRetry={() => ticketsQuery.refetch()} />
      ) : items.length === 0 ? (
        <EmptyState icon={LifeBuoy} title="No support tickets" description="False-positive appeals submitted from access-denied pages appear here." />
      ) : (
        <Card>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Reference</TableHead>
                <TableHead>Requester</TableHead>
                <TableHead>Rule / Path</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Submitted</TableHead>
                <TableHead className="text-right">Review</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((t) => (
                <TableRow key={t.id}>
                  <TableCell className="font-mono text-xs font-medium text-foreground">{t.reference_code}</TableCell>
                  <TableCell>
                    <div className="text-xs font-medium text-foreground">{t.requester_email}</div>
                    <div className="text-xs text-muted-foreground truncate max-w-[220px]">{t.subject}</div>
                  </TableCell>
                  <TableCell className="text-xs">
                    <div className="text-foreground">{t.matched_rule_name || '—'}</div>
                    <div className="font-mono text-[11px] text-muted-foreground">{t.request_path || '/'}</div>
                  </TableCell>
                  <TableCell><StatusBadge status={t.status} /></TableCell>
                  <TableCell className="text-xs text-muted-foreground whitespace-nowrap">{formatDateTime(t.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <Button variant="outline" size="sm" onClick={() => openTicket(t)}>
                      Inspect
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Card>
      )}

      <Dialog open={Boolean(selected)} onOpenChange={(open) => { if (!open) setSelected(null) }}>
        <DialogContent>
          {selected && (
            <>
              <DialogHeader>
                <DialogTitle>{selected.reference_code} · {selected.subject}</DialogTitle>
                <DialogDescription>
                  From {selected.requester_name || selected.requester_email} ({selected.requester_email})
                </DialogDescription>
              </DialogHeader>
              <div className="space-y-3 text-xs">
                <div className="rounded-md border border-border bg-elevated/40 p-3 space-y-1">
                  <p><span className="font-medium text-foreground">Matched Rule:</span> {selected.matched_rule_name || '—'}</p>
                  <p><span className="font-medium text-foreground">Denial Reason:</span> {selected.denial_reason || '—'}</p>
                  <p><span className="font-medium text-foreground">Path:</span> <code className="font-mono">{selected.request_path || '/'}</code></p>
                </div>
                <p className="text-sm text-foreground whitespace-pre-line">{selected.message}</p>
                <div className="space-y-1.5">
                  <Label htmlFor="ticket-status">Status</Label>
                  <select
                    id="ticket-status"
                    value={nextStatus}
                    onChange={(e) => setNextStatus(e.target.value as typeof nextStatus)}
                    className="h-10 w-full rounded-md border border-border bg-input px-3 text-sm text-foreground"
                  >
                    <option value="open">Open</option>
                    <option value="investigating">Investigating</option>
                    <option value="resolved">Resolved</option>
                    <option value="dismissed">Dismissed</option>
                  </select>
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="ticket-notes">Administrator Notes</Label>
                  <Textarea
                    id="ticket-notes"
                    rows={3}
                    value={adminNotes}
                    onChange={(e) => setAdminNotes(e.target.value)}
                    placeholder="Record policy adjustment or resolution summary..."
                  />
                </div>
              </div>
              <DialogFooter>
                <Button type="button" variant="outline" onClick={() => setSelected(null)}>Cancel</Button>
                <Button type="button" loading={updateMutation.isPending} onClick={() => updateMutation.mutate()}>
                  Save update
                </Button>
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}
