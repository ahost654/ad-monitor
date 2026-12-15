import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from 'react-router-dom'
import { toast } from 'sonner'
import {
  ExternalLink,
  Globe,
  MoreHorizontal,
  Pause,
  Play,
  Plus,
  Search,
  Trash2,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { CreateCampaignDialog } from '@/features/campaigns/CreateCampaignDialog'
import { apiRequest, ApiError } from '@/lib/api'
import { formatDate } from '@/lib/format'
import type { Campaign } from '@/types/api'

export default function CampaignsPage() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const [createOpen, setCreateOpen] = useState(false)
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState<string>('all')
  const [deleteTarget, setDeleteTarget] = useState<Campaign | null>(null)

  const campaignsQuery = useQuery<Campaign[]>({
    queryKey: ['campaigns'],
    queryFn: () => apiRequest<Campaign[]>('/api/v1/campaigns'),
  })

  const statusMutation = useMutation({
    mutationFn: ({ id, action }: { id: string; action: 'pause' | 'resume' }) =>
      apiRequest(`/api/v1/campaigns/${id}/${action}`, { method: 'POST' }),
    onSuccess: (_, vars) => {
      queryClient.invalidateQueries({ queryKey: ['campaigns'] })
      queryClient.invalidateQueries({ queryKey: ['dashboard'] })
      toast.success(vars.action === 'pause' ? 'Campaign paused' : 'Campaign resumed')
    },
    onError: (err) => {
      toast.error(err instanceof ApiError ? err.message : 'Unable to update campaign')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => apiRequest(`/api/v1/campaigns/${id}`, { method: 'DELETE' }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['campaigns'] })
      queryClient.invalidateQueries({ queryKey: ['dashboard'] })
      setDeleteTarget(null)
      toast.success('Campaign deleted')
    },
    onError: (err) => {
      toast.error(err instanceof ApiError ? err.message : 'Unable to delete campaign')
    },
  })

  const filtered = useMemo(() => {
    const list = campaignsQuery.data ?? []
    const q = search.trim().toLowerCase()
    return list.filter((c) => {
      if (statusFilter !== 'all' && c.status !== statusFilter) return false
      if (!q) return true
      return (
        c.name.toLowerCase().includes(q) ||
        c.public_id.toLowerCase().includes(q) ||
        c.website_url.toLowerCase().includes(q) ||
        c.destination_url.toLowerCase().includes(q)
      )
    })
  }, [campaignsQuery.data, search, statusFilter])

  return (
    <div className="space-y-6">
      <PageHeader
        title="Campaigns"
        description="Manage connected websites, destination links, and campaign status."
        breadcrumbs={[{ label: 'Overview', to: '/app' }, { label: 'Campaigns' }]}
        actions={
          <Button onClick={() => setCreateOpen(true)}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            Create Campaign
          </Button>
        }
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="relative w-full sm:max-w-xs">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search campaigns or URLs..."
            className="pl-9"
            aria-label="Search campaigns"
          />
        </div>
        <div className="flex flex-wrap items-center gap-1.5" role="group" aria-label="Filter by status">
          {(['all', 'active', 'paused', 'expired', 'suspended'] as const).map((status) => (
            <Button
              key={status}
              type="button"
              size="sm"
              variant={statusFilter === status ? 'default' : 'outline'}
              onClick={() => setStatusFilter(status)}
              className="capitalize"
            >
              {status}
            </Button>
          ))}
        </div>
      </div>

      {campaignsQuery.isLoading ? (
        <Card>
          <CardContent className="p-6 space-y-3">
            <Skeleton className="h-10 w-full" />
            <Skeleton className="h-12 w-full" />
            <Skeleton className="h-12 w-full" />
            <Skeleton className="h-12 w-full" />
          </CardContent>
        </Card>
      ) : campaignsQuery.isError ? (
        <ErrorState
          message={campaignsQuery.error instanceof Error ? campaignsQuery.error.message : 'Could not load campaigns.'}
          onRetry={() => campaignsQuery.refetch()}
        />
      ) : filtered.length === 0 ? (
        <EmptyState
          icon={Globe}
          title={campaignsQuery.data?.length ? 'No matching campaigns' : 'No campaigns yet'}
          description={
            campaignsQuery.data?.length
              ? 'Try clearing your search or status filter.'
              : 'Create your first campaign by connecting a website URL and a destination URL.'
          }
          action={
            campaignsQuery.data?.length ? (
              <Button variant="outline" onClick={() => { setSearch(''); setStatusFilter('all') }}>
                Reset filters
              </Button>
            ) : (
              <Button onClick={() => setCreateOpen(true)}>
                <Plus className="h-4 w-4" aria-hidden="true" />
                Create Campaign
              </Button>
            )
          }
        />
      ) : (
        <>
          {/* Desktop Table */}
          <Card className="hidden md:block">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Campaign</TableHead>
                  <TableHead>Website URL</TableHead>
                  <TableHead>Destination URL</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Visits</TableHead>
                  <TableHead>Created</TableHead>
                  <TableHead className="w-12 text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {filtered.map((c) => (
                  <TableRow key={c.id}>
                    <TableCell>
                      <Link to={`/app/campaigns/${c.id}`} className="font-medium text-foreground hover:text-primary transition-colors">
                        {c.name}
                      </Link>
                      <div className="font-mono text-xs text-muted-foreground">{c.public_id}</div>
                    </TableCell>
                    <TableCell className="max-w-[210px] truncate text-text-secondary" title={c.website_url}>
                      {c.website_url}
                    </TableCell>
                    <TableCell className="max-w-[210px] truncate text-text-secondary" title={c.destination_url}>
                      {c.destination_url}
                    </TableCell>
                    <TableCell>
                      <StatusBadge status={c.status} />
                    </TableCell>
                    <TableCell className="text-right font-medium tabular-nums">
                      {c.visits.toLocaleString('en-US')}
                    </TableCell>
                    <TableCell className="text-muted-foreground whitespace-nowrap">{formatDate(c.created_at)}</TableCell>
                    <TableCell className="text-right">
                      <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                          <Button variant="ghost" size="icon-sm" aria-label={`Actions for ${c.name}`}>
                            <MoreHorizontal className="h-4 w-4" aria-hidden="true" />
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          <DropdownMenuItem onSelect={() => navigate(`/app/campaigns/${c.id}`)}>
                            <ExternalLink aria-hidden="true" />
                            <span>View details & stats</span>
                          </DropdownMenuItem>
                          {c.status === 'active' && (
                            <DropdownMenuItem onSelect={() => statusMutation.mutate({ id: c.id, action: 'pause' })}>
                              <Pause aria-hidden="true" />
                              <span>Pause campaign</span>
                            </DropdownMenuItem>
                          )}
                          {c.status === 'paused' && (
                            <DropdownMenuItem onSelect={() => statusMutation.mutate({ id: c.id, action: 'resume' })}>
                              <Play aria-hidden="true" />
                              <span>Resume campaign</span>
                            </DropdownMenuItem>
                          )}
                          <DropdownMenuSeparator />
                          <DropdownMenuItem
                            className="text-destructive focus:text-destructive"
                            onSelect={() => setDeleteTarget(c)}
                          >
                            <Trash2 aria-hidden="true" />
                            <span>Delete campaign</span>
                          </DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Card>

          {/* Mobile Card List */}
          <div className="space-y-3 md:hidden">
            {filtered.map((c) => (
              <Card key={c.id}>
                <CardContent className="p-4 space-y-3">
                  <div className="flex items-start justify-between gap-2">
                    <div className="min-w-0">
                      <Link to={`/app/campaigns/${c.id}`} className="font-medium text-foreground hover:text-primary block truncate">
                        {c.name}
                      </Link>
                      <div className="font-mono text-xs text-muted-foreground">{c.public_id}</div>
                    </div>
                    <StatusBadge status={c.status} />
                  </div>
                  <div className="space-y-1 text-xs">
                    <div className="truncate text-text-secondary">
                      <span className="text-muted-foreground">Website: </span>
                      {c.website_url}
                    </div>
                    <div className="truncate text-text-secondary">
                      <span className="text-muted-foreground">Destination: </span>
                      {c.destination_url}
                    </div>
                  </div>
                  <div className="flex items-center justify-between pt-2 border-t border-border text-xs text-muted-foreground">
                    <span className="tabular-nums font-medium text-foreground">
                      {c.visits.toLocaleString('en-US')} visits
                    </span>
                    <div className="flex items-center gap-2">
                      <Button asChild variant="outline" size="sm">
                        <Link to={`/app/campaigns/${c.id}`}>Details</Link>
                      </Button>
                      {c.status === 'active' && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => statusMutation.mutate({ id: c.id, action: 'pause' })}
                        >
                          Pause
                        </Button>
                      )}
                      {c.status === 'paused' && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => statusMutation.mutate({ id: c.id, action: 'resume' })}
                        >
                          Resume
                        </Button>
                      )}
                    </div>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </>
      )}

      <CreateCampaignDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onCreated={() => {
          queryClient.invalidateQueries({ queryKey: ['campaigns'] })
          queryClient.invalidateQueries({ queryKey: ['dashboard'] })
        }}
      />

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => { if (!open) setDeleteTarget(null) }}
        title="Delete campaign?"
        description={`Deleting ${deleteTarget?.name ?? 'this campaign'} disables routing and removes it from your active list.`}
        confirmLabel="Delete campaign"
        destructive
        loading={deleteMutation.isPending}
        onConfirm={() => { if (deleteTarget) deleteMutation.mutate(deleteTarget.id) }}
      />
    </div>
  )
}
