import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Ban, BarChart3, Globe, Play, Search, Trash2 } from 'lucide-react'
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
import { ConfirmDialog } from '@/components/confirm-dialog'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, apiRequestRaw, ApiError, type PaginatedResult } from '@/lib/api'
import { formatDate } from '@/lib/format'
import type { Campaign, CampaignStats } from '@/types/api'

export default function AdminCampaignsPage() {
  const queryClient = useQueryClient()
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')
  const [offset, setOffset] = useState(0)
  const [deleteTarget, setDeleteTarget] = useState<Campaign | null>(null)
  const [statsTarget, setStatsTarget] = useState<Campaign | null>(null)

  const limit = 20
  const campaignsQuery = useQuery<PaginatedResult<Campaign>>({
    queryKey: ['admin', 'campaigns', query, status, offset],
    queryFn: () => {
      const params = new URLSearchParams({ limit: String(limit), offset: String(offset) })
      if (query.trim()) params.set('q', query.trim())
      if (status) params.set('status', status)
      return apiRequestRaw<PaginatedResult<Campaign>>(`/api/v1/admin/campaigns?${params.toString()}`)
    },
  })

  const statsQuery = useQuery<CampaignStats>({
    queryKey: ['admin', 'campaign-stats', statsTarget?.id],
    queryFn: () => apiRequest<CampaignStats>(`/api/v1/admin/campaigns/${statsTarget!.id}/stats`),
    enabled: Boolean(statsTarget),
  })

  const actionMutation = useMutation({
    mutationFn: ({ id, action }: { id: string; action: 'suspend' | 'reactivate' | 'delete' }) =>
      action === 'delete'
        ? apiRequest(`/api/v1/admin/campaigns/${id}`, { method: 'DELETE' })
        : apiRequest(`/api/v1/admin/campaigns/${id}/${action}`, { method: 'POST' }),
    onSuccess: (_, vars) => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'campaigns'] })
      setDeleteTarget(null)
      toast.success(`Campaign ${vars.action === 'delete' ? 'deleted' : vars.action === 'suspend' ? 'suspended' : 'reactivated'}`)
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Action failed'),
  })

  const items = campaignsQuery.data?.data ?? []
  const total = campaignsQuery.data?.total ?? 0

  return (
    <div className="space-y-6">
      <PageHeader
        title="Campaigns"
        description="Inspect customer campaigns, view traffic stats, or suspend policy-violating campaigns."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'Campaigns' }]}
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="relative w-full sm:max-w-xs">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          <Input
            value={query}
            onChange={(e) => { setQuery(e.target.value); setOffset(0) }}
            placeholder="Search campaign, URL, or owner email..."
            className="pl-9"
          />
        </div>
        <div className="flex flex-wrap gap-1.5">
          {['', 'active', 'paused', 'expired', 'suspended'].map((s) => (
            <Button
              key={s || 'all'}
              size="sm"
              variant={status === s ? 'default' : 'outline'}
              onClick={() => { setStatus(s); setOffset(0) }}
              className="capitalize"
            >
              {s || 'All'}
            </Button>
          ))}
        </div>
      </div>

      {campaignsQuery.isLoading ? (
        <Card><CardContent className="p-6 space-y-3"><Skeleton className="h-10 w-full" /><Skeleton className="h-12 w-full" /></CardContent></Card>
      ) : campaignsQuery.isError ? (
        <ErrorState message={campaignsQuery.error.message} onRetry={() => campaignsQuery.refetch()} />
      ) : items.length === 0 ? (
        <EmptyState icon={Globe} title="No campaigns found" description="No campaigns match the current filters." />
      ) : (
        <Card>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Campaign</TableHead>
                <TableHead>Website URL</TableHead>
                <TableHead>Destination URL</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="text-right">Visits</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((c) => (
                <TableRow key={c.id}>
                  <TableCell>
                    <div className="font-medium text-foreground">{c.name}</div>
                    <div className="font-mono text-xs text-muted-foreground">{c.public_id}</div>
                  </TableCell>
                  <TableCell className="max-w-[180px] truncate text-xs text-text-secondary">{c.website_url}</TableCell>
                  <TableCell className="max-w-[180px] truncate text-xs text-text-secondary">{c.destination_url}</TableCell>
                  <TableCell><StatusBadge status={c.status} /></TableCell>
                  <TableCell className="text-right tabular-nums">{c.visits.toLocaleString('en-US')}</TableCell>
                  <TableCell className="text-xs text-muted-foreground">{formatDate(c.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <div className="inline-flex items-center gap-1">
                      <Button variant="ghost" size="icon-sm" onClick={() => setStatsTarget(c)} aria-label="View statistics">
                        <BarChart3 className="h-4 w-4" aria-hidden="true" />
                      </Button>
                      {c.status === 'suspended' ? (
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          onClick={() => actionMutation.mutate({ id: c.id, action: 'reactivate' })}
                          aria-label="Reactivate campaign"
                        >
                          <Play className="h-4 w-4 text-success" aria-hidden="true" />
                        </Button>
                      ) : (
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          onClick={() => actionMutation.mutate({ id: c.id, action: 'suspend' })}
                          aria-label="Suspend campaign"
                        >
                          <Ban className="h-4 w-4 text-warning" aria-hidden="true" />
                        </Button>
                      )}
                      <Button variant="ghost" size="icon-sm" onClick={() => setDeleteTarget(c)} aria-label="Delete campaign">
                        <Trash2 className="h-4 w-4 text-destructive" aria-hidden="true" />
                      </Button>
                    </div>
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

      <Dialog open={Boolean(statsTarget)} onOpenChange={(open) => { if (!open) setStatsTarget(null) }}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{statsTarget?.name} — Aggregated Stats</DialogTitle>
            <DialogDescription>Last 30 days of aggregated campaign traffic.</DialogDescription>
          </DialogHeader>
          {statsQuery.isLoading ? (
            <Skeleton className="h-24 w-full" />
          ) : (
            <div className="grid grid-cols-3 gap-3 text-center">
              <div className="rounded-md border border-border p-3">
                <div className="text-xs text-muted-foreground">Total Visits</div>
                <div className="mt-1 text-xl font-semibold tabular-nums">{statsQuery.data?.visits ?? 0}</div>
              </div>
              <div className="rounded-md border border-border p-3">
                <div className="text-xs text-muted-foreground">Redirects</div>
                <div className="mt-1 text-xl font-semibold tabular-nums">{statsQuery.data?.destination_visits ?? 0}</div>
              </div>
              <div className="rounded-md border border-border p-3">
                <div className="text-xs text-muted-foreground">Blocked</div>
                <div className="mt-1 text-xl font-semibold tabular-nums">{statsQuery.data?.blocked ?? 0}</div>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => { if (!open) setDeleteTarget(null) }}
        title="Delete campaign?"
        description={`Deleting ${deleteTarget?.name ?? 'this campaign'} stops routing immediately.`}
        confirmLabel="Delete"
        destructive
        loading={actionMutation.isPending}
        onConfirm={() => { if (deleteTarget) actionMutation.mutate({ id: deleteTarget.id, action: 'delete' }) }}
      />
    </div>
  )
}
