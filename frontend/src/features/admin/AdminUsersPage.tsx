import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Ban, CheckCircle2, Gift, KeyRound, Search, UserCheck, Users } from 'lucide-react'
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
import { Input, Label } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, apiRequestRaw, ApiError, type PaginatedResult } from '@/lib/api'
import { formatDate, formatDateTime, formatLimit, formatUSDT } from '@/lib/format'
import type { Campaign, Invoice, Plan, Subscription, User } from '@/types/api'

export default function AdminUsersPage() {
  const queryClient = useQueryClient()
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')
  const [offset, setOffset] = useState(0)
  const [selectedUser, setSelectedUser] = useState<User | null>(null)
  const [grantPlanId, setGrantPlanId] = useState('')
  const [extendDays, setExtendDays] = useState('7')
  const [confirmAction, setConfirmAction] = useState<{ type: 'suspend' | 'revoke'; user: User } | null>(null)

  const limit = 20
  const usersQuery = useQuery<PaginatedResult<User>>({
    queryKey: ['admin', 'users', query, status, offset],
    queryFn: () => {
      const params = new URLSearchParams({ limit: String(limit), offset: String(offset) })
      if (query.trim()) params.set('q', query.trim())
      if (status) params.set('status', status)
      return apiRequestRaw<PaginatedResult<User>>(`/api/v1/admin/users?${params.toString()}`)
    },
  })

  const plansQuery = useQuery<Plan[]>({
    queryKey: ['admin', 'plans'],
    queryFn: () => apiRequest<Plan[]>('/api/v1/admin/plans'),
  })

  const userSubQuery = useQuery<Subscription | null>({
    queryKey: ['admin', 'user-sub', selectedUser?.id],
    queryFn: () => apiRequest<Subscription | null>(`/api/v1/admin/users/${selectedUser!.id}/subscription`),
    enabled: Boolean(selectedUser),
  })

  const userCampaignsQuery = useQuery<Campaign[]>({
    queryKey: ['admin', 'user-campaigns', selectedUser?.id],
    queryFn: () => apiRequest<Campaign[]>(`/api/v1/admin/users/${selectedUser!.id}/campaigns`),
    enabled: Boolean(selectedUser),
  })

  const userPaymentsQuery = useQuery<Invoice[]>({
    queryKey: ['admin', 'user-payments', selectedUser?.id],
    queryFn: () => apiRequest<Invoice[]>(`/api/v1/admin/users/${selectedUser!.id}/payments`),
    enabled: Boolean(selectedUser),
  })

  const statusMutation = useMutation({
    mutationFn: ({ id, action }: { id: string; action: 'suspend' | 'reactivate' }) =>
      apiRequest(`/api/v1/admin/users/${id}/${action}`, { method: 'POST' }),
    onSuccess: (_, vars) => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'users'] })
      setConfirmAction(null)
      if (selectedUser?.id === vars.id) {
        setSelectedUser({ ...selectedUser, status: vars.action === 'suspend' ? 'suspended' : 'active' })
      }
      toast.success(vars.action === 'suspend' ? 'User suspended' : 'User reactivated')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to update user'),
  })

  const revokeMutation = useMutation({
    mutationFn: (id: string) => apiRequest(`/api/v1/admin/users/${id}/revoke-sessions`, { method: 'POST' }),
    onSuccess: () => {
      setConfirmAction(null)
      toast.success('All user sessions revoked')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to revoke sessions'),
  })

  const grantMutation = useMutation({
    mutationFn: ({ id, planId }: { id: string; planId: string }) =>
      apiRequest(`/api/v1/admin/users/${id}/grant-subscription`, {
        method: 'POST',
        body: JSON.stringify({ plan_id: planId }),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'user-sub', selectedUser?.id] })
      queryClient.invalidateQueries({ queryKey: ['admin', 'overview'] })
      toast.success('Subscription granted')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to grant subscription'),
  })

  const extendMutation = useMutation({
    mutationFn: ({ id, days }: { id: string; days: number }) =>
      apiRequest(`/api/v1/admin/users/${id}/extend-subscription`, {
        method: 'POST',
        body: JSON.stringify({ days }),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'user-sub', selectedUser?.id] })
      toast.success('Subscription extended')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to extend subscription'),
  })

  const users = usersQuery.data?.data ?? []
  const total = usersQuery.data?.total ?? 0

  return (
    <div className="space-y-6">
      <PageHeader
        title="Users"
        description="Search accounts, review campaigns and payments, grant subscriptions, or suspend access."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'Users' }]}
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="relative w-full sm:max-w-xs">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          <Input
            value={query}
            onChange={(e) => { setQuery(e.target.value); setOffset(0) }}
            placeholder="Search email or name..."
            className="pl-9"
            aria-label="Search users"
          />
        </div>
        <div className="flex flex-wrap gap-1.5">
          {[
            { value: '', label: 'All' },
            { value: 'active', label: 'Active' },
            { value: 'pending', label: 'Pending' },
            { value: 'suspended', label: 'Suspended' },
            { value: 'administrator', label: 'Admins' },
          ].map((f) => (
            <Button
              key={f.label}
              type="button"
              size="sm"
              variant={status === f.value ? 'default' : 'outline'}
              onClick={() => { setStatus(f.value); setOffset(0) }}
            >
              {f.label}
            </Button>
          ))}
        </div>
      </div>

      {usersQuery.isLoading ? (
        <Card><CardContent className="p-6 space-y-3"><Skeleton className="h-10 w-full" /><Skeleton className="h-12 w-full" /></CardContent></Card>
      ) : usersQuery.isError ? (
        <ErrorState message={usersQuery.error.message} onRetry={() => usersQuery.refetch()} />
      ) : users.length === 0 ? (
        <EmptyState icon={Users} title="No users found" description="Try another search query or status filter." />
      ) : (
        <Card>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>User</TableHead>
                <TableHead>Role</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>2FA</TableHead>
                <TableHead>Joined</TableHead>
                <TableHead className="text-right">Manage</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {users.map((u) => (
                <TableRow key={u.id}>
                  <TableCell>
                    <div className="font-medium text-foreground">{u.display_name || '—'}</div>
                    <div className="text-xs text-muted-foreground">{u.email}</div>
                  </TableCell>
                  <TableCell className="capitalize text-xs text-text-secondary">{u.role}</TableCell>
                  <TableCell><StatusBadge status={u.status} /></TableCell>
                  <TableCell className="text-xs text-muted-foreground">{u.totp_enabled ? 'Enabled' : 'Off'}</TableCell>
                  <TableCell className="text-xs text-muted-foreground">{formatDate(u.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <Button type="button" variant="outline" size="sm" onClick={() => setSelectedUser(u)}>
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

      {/* User Inspection Dialog */}
      <Dialog open={Boolean(selectedUser)} onOpenChange={(open) => { if (!open) setSelectedUser(null) }}>
        <DialogContent className="max-w-2xl">
          {selectedUser && (
            <>
              <DialogHeader>
                <DialogTitle className="flex items-center gap-2.5">
                  <span>{selectedUser.display_name || selectedUser.email}</span>
                  <StatusBadge status={selectedUser.status} />
                </DialogTitle>
                <DialogDescription>{selectedUser.email} · Joined {formatDateTime(selectedUser.created_at)}</DialogDescription>
              </DialogHeader>

              <div className="space-y-5 text-sm">
                {/* Account Controls */}
                <div className="flex flex-wrap gap-2">
                  {selectedUser.status === 'suspended' ? (
                    <Button
                      size="sm"
                      variant="outline"
                      loading={statusMutation.isPending}
                      onClick={() => statusMutation.mutate({ id: selectedUser.id, action: 'reactivate' })}
                    >
                      <UserCheck className="h-3.5 w-3.5" aria-hidden="true" />
                      Reactivate account
                    </Button>
                  ) : (
                    <Button
                      size="sm"
                      variant="destructive"
                      onClick={() => setConfirmAction({ type: 'suspend', user: selectedUser })}
                    >
                      <Ban className="h-3.5 w-3.5" aria-hidden="true" />
                      Suspend account
                    </Button>
                  )}
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => setConfirmAction({ type: 'revoke', user: selectedUser })}
                  >
                    <KeyRound className="h-3.5 w-3.5" aria-hidden="true" />
                    Revoke sessions
                  </Button>
                </div>

                {/* Subscription Management */}
                <div className="rounded-md border border-border bg-elevated/40 p-4 space-y-3">
                  <div className="flex items-center justify-between">
                    <span className="font-medium text-foreground">Subscription</span>
                    {userSubQuery.data && <StatusBadge status={userSubQuery.data.status} />}
                  </div>
                  {userSubQuery.data ? (
                    <p className="text-xs text-text-secondary">
                      {userSubQuery.data.plan_name} ({formatLimit(userSubQuery.data.campaign_limit)}) · Expires{' '}
                      {formatDateTime(userSubQuery.data.expires_at)}
                    </p>
                  ) : (
                    <p className="text-xs text-muted-foreground">No subscription on file.</p>
                  )}

                  <div className="grid gap-3 sm:grid-cols-[1fr_auto] items-end pt-1">
                    <div className="space-y-1">
                      <Label>Grant Plan (Admin)</Label>
                      <Select value={grantPlanId} onValueChange={setGrantPlanId}>
                        <SelectTrigger>
                          <SelectValue placeholder="Choose a plan to grant..." />
                        </SelectTrigger>
                        <SelectContent>
                          {(plansQuery.data ?? []).map((p) => (
                            <SelectItem key={p.id} value={p.id}>
                              {p.display_name} ({formatLimit(p.campaign_limit)})
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>
                    <Button
                      size="sm"
                      disabled={!grantPlanId}
                      loading={grantMutation.isPending}
                      onClick={() => grantMutation.mutate({ id: selectedUser.id, planId: grantPlanId })}
                    >
                      <Gift className="h-3.5 w-3.5" aria-hidden="true" />
                      Grant
                    </Button>
                  </div>

                  {userSubQuery.data && (
                    <div className="grid gap-3 sm:grid-cols-[1fr_auto] items-end">
                      <div className="space-y-1">
                        <Label htmlFor="extend-days">Extend Current Subscription (days)</Label>
                        <Input
                          id="extend-days"
                          type="number"
                          min={1}
                          max={365}
                          value={extendDays}
                          onChange={(e) => setExtendDays(e.target.value)}
                        />
                      </div>
                      <Button
                        size="sm"
                        variant="outline"
                        loading={extendMutation.isPending}
                        onClick={() => extendMutation.mutate({ id: selectedUser.id, days: Number(extendDays) || 7 })}
                      >
                        <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />
                        Extend
                      </Button>
                    </div>
                  )}
                </div>

                {/* User Campaigns & Payments Summary */}
                <div className="grid gap-4 sm:grid-cols-2">
                  <div className="rounded-md border border-border p-3 space-y-2">
                    <h4 className="text-xs font-medium text-muted-foreground">
                      Campaigns ({userCampaignsQuery.data?.length ?? 0})
                    </h4>
                    {(userCampaignsQuery.data ?? []).slice(0, 5).map((c) => (
                      <div key={c.id} className="flex items-center justify-between gap-2 text-xs">
                        <span className="truncate text-foreground">{c.name}</span>
                        <StatusBadge status={c.status} />
                      </div>
                    ))}
                    {(userCampaignsQuery.data?.length ?? 0) === 0 && (
                      <p className="text-xs text-muted-foreground">None</p>
                    )}
                  </div>
                  <div className="rounded-md border border-border p-3 space-y-2">
                    <h4 className="text-xs font-medium text-muted-foreground">
                      Payments ({userPaymentsQuery.data?.length ?? 0})
                    </h4>
                    {(userPaymentsQuery.data ?? []).slice(0, 5).map((inv) => (
                      <div key={inv.id} className="flex items-center justify-between gap-2 text-xs">
                        <span className="tabular-nums text-foreground">{formatUSDT(inv.amount_micro)} USDT</span>
                        <StatusBadge status={inv.status} />
                      </div>
                    ))}
                    {(userPaymentsQuery.data?.length ?? 0) === 0 && (
                      <p className="text-xs text-muted-foreground">None</p>
                    )}
                  </div>
                </div>
              </div>

              <DialogFooter>
                <Button variant="outline" onClick={() => setSelectedUser(null)}>Close</Button>
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={Boolean(confirmAction)}
        onOpenChange={(open) => { if (!open) setConfirmAction(null) }}
        title={confirmAction?.type === 'suspend' ? 'Suspend account?' : 'Revoke all sessions?'}
        description={
          confirmAction?.type === 'suspend'
            ? `Suspending ${confirmAction.user.email} immediately revokes active sessions and stops campaign routing.`
            : `All active sessions for ${confirmAction?.user.email} will be signed out.`
        }
        confirmLabel={confirmAction?.type === 'suspend' ? 'Suspend user' : 'Revoke sessions'}
        destructive
        loading={statusMutation.isPending || revokeMutation.isPending}
        onConfirm={() => {
          if (!confirmAction) return
          if (confirmAction.type === 'suspend') {
            statusMutation.mutate({ id: confirmAction.user.id, action: 'suspend' })
          } else {
            revokeMutation.mutate(confirmAction.user.id)
          }
        }}
      />
    </div>
  )
}
