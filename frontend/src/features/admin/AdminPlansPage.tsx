import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Pencil, Plus } from 'lucide-react'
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
import { Switch } from '@/components/ui/switch'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { apiRequest, ApiError } from '@/lib/api'
import { formatLimit, formatUSDT } from '@/lib/format'
import type { Plan, PlanDuration } from '@/types/api'

interface PlanDraft {
  id?: string
  display_name: string
  duration: PlanDuration
  campaign_limit: string
  unlimited: boolean
  price: string
  enabled: boolean
  display_order: string
}

const EMPTY_DRAFT: PlanDraft = {
  display_name: '',
  duration: 'monthly',
  campaign_limit: '10',
  unlimited: false,
  price: '25.00',
  enabled: false,
  display_order: '100',
}

export default function AdminPlansPage() {
  const queryClient = useQueryClient()
  const [editing, setEditing] = useState<PlanDraft | null>(null)

  const plansQuery = useQuery<Plan[]>({
    queryKey: ['admin', 'plans'],
    queryFn: () => apiRequest<Plan[]>('/api/v1/admin/plans'),
  })

  const toggleMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) =>
      apiRequest(`/api/v1/admin/plans/${id}/${enabled ? 'enable' : 'disable'}`, { method: 'POST' }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'plans'] })
      queryClient.invalidateQueries({ queryKey: ['plans', 'public'] })
      toast.success('Plan availability updated')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to update plan'),
  })

  const saveMutation = useMutation({
    mutationFn: (draft: PlanDraft) => {
      const payload = {
        display_name: draft.display_name.trim(),
        duration: draft.duration,
        campaign_limit: draft.unlimited ? null : Number(draft.campaign_limit),
        price: draft.price.trim(),
        enabled: draft.enabled,
        display_order: Number(draft.display_order) || 0,
      }
      if (draft.id) {
        return apiRequest(`/api/v1/admin/plans/${draft.id}`, { method: 'PATCH', body: JSON.stringify(payload) })
      }
      return apiRequest('/api/v1/admin/plans', { method: 'POST', body: JSON.stringify(payload) })
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'plans'] })
      queryClient.invalidateQueries({ queryKey: ['plans', 'public'] })
      setEditing(null)
      toast.success('Plan saved')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to save plan'),
  })

  const openEdit = (plan: Plan) => {
    setEditing({
      id: plan.id,
      display_name: plan.display_name,
      duration: plan.duration,
      campaign_limit: plan.campaign_limit === null ? '' : String(plan.campaign_limit),
      unlimited: plan.campaign_limit === null,
      price: formatUSDT(plan.price_micro).replace(/,/g, ''),
      enabled: plan.enabled,
      display_order: String(plan.display_order),
    })
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Subscription Plans"
        description="Configure pricing, campaign limits, display order, and checkout availability. Disabling a plan never cancels existing subscriptions."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'Subscription Plans' }]}
        actions={
          <Button onClick={() => setEditing(EMPTY_DRAFT)}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            Create Plan
          </Button>
        }
      />

      {plansQuery.isLoading ? (
        <Card><CardContent className="p-6 space-y-3"><Skeleton className="h-12 w-full" /><Skeleton className="h-12 w-full" /></CardContent></Card>
      ) : plansQuery.isError ? (
        <ErrorState message={plansQuery.error.message} onRetry={() => plansQuery.refetch()} />
      ) : (
        <Card>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Plan</TableHead>
                <TableHead>Duration</TableHead>
                <TableHead>Campaign Limit</TableHead>
                <TableHead className="text-right">USDT Price</TableHead>
                <TableHead className="text-right">Order</TableHead>
                <TableHead>Enabled</TableHead>
                <TableHead className="text-right">Edit</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {(plansQuery.data ?? []).map((plan) => (
                <TableRow key={plan.id}>
                  <TableCell>
                    <div className="font-medium text-foreground">{plan.display_name}</div>
                    <div className="font-mono text-xs text-muted-foreground">{plan.code}</div>
                  </TableCell>
                  <TableCell className="capitalize text-text-secondary">{plan.duration}</TableCell>
                  <TableCell>{formatLimit(plan.campaign_limit)}</TableCell>
                  <TableCell className="text-right font-semibold tabular-nums">{formatUSDT(plan.price_micro)} USDT</TableCell>
                  <TableCell className="text-right tabular-nums text-muted-foreground">{plan.display_order}</TableCell>
                  <TableCell>
                    <Switch
                      checked={plan.enabled}
                      onCheckedChange={(checked) => toggleMutation.mutate({ id: plan.id, enabled: checked })}
                      aria-label={`Enable ${plan.display_name}`}
                    />
                  </TableCell>
                  <TableCell className="text-right">
                    <Button variant="ghost" size="icon-sm" onClick={() => openEdit(plan)} aria-label={`Edit ${plan.display_name}`}>
                      <Pencil className="h-4 w-4" aria-hidden="true" />
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Card>
      )}

      <Dialog open={Boolean(editing)} onOpenChange={(open) => { if (!open) setEditing(null) }}>
        <DialogContent>
          {editing && (
            <>
              <DialogHeader>
                <DialogTitle>{editing.id ? 'Edit Plan' : 'Create Plan'}</DialogTitle>
                <DialogDescription>Existing invoices retain their original price snapshot.</DialogDescription>
              </DialogHeader>
              <div className="space-y-4">
                <div className="space-y-1.5">
                  <Label htmlFor="plan-name">Display name</Label>
                  <Input
                    id="plan-name"
                    value={editing.display_name}
                    onChange={(e) => setEditing({ ...editing, display_name: e.target.value })}
                  />
                </div>
                <div className="grid gap-3 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label>Duration</Label>
                    <Select
                      value={editing.duration}
                      onValueChange={(v) => setEditing({ ...editing, duration: v as PlanDuration })}
                    >
                      <SelectTrigger><SelectValue /></SelectTrigger>
                      <SelectContent>
                        <SelectItem value="daily">Daily (24 hours)</SelectItem>
                        <SelectItem value="weekly">Weekly (7 days)</SelectItem>
                        <SelectItem value="monthly">Monthly (30 days)</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="plan-price">USDT Price</Label>
                    <Input
                      id="plan-price"
                      value={editing.price}
                      onChange={(e) => setEditing({ ...editing, price: e.target.value })}
                      className="font-mono"
                    />
                  </div>
                </div>
                <div className="grid gap-3 sm:grid-cols-2 items-end">
                  <div className="space-y-1.5">
                    <Label htmlFor="plan-limit">Campaign limit</Label>
                    <Input
                      id="plan-limit"
                      type="number"
                      min={1}
                      disabled={editing.unlimited}
                      value={editing.unlimited ? '' : editing.campaign_limit}
                      placeholder={editing.unlimited ? 'Unlimited' : '10'}
                      onChange={(e) => setEditing({ ...editing, campaign_limit: e.target.value })}
                    />
                  </div>
                  <div className="flex items-center gap-2 pb-2">
                    <Switch
                      checked={editing.unlimited}
                      onCheckedChange={(checked) => setEditing({ ...editing, unlimited: checked })}
                      id="plan-unlim"
                    />
                    <Label htmlFor="plan-unlim">Unlimited campaigns</Label>
                  </div>
                </div>
                <div className="grid gap-3 sm:grid-cols-2 items-end">
                  <div className="space-y-1.5">
                    <Label htmlFor="plan-order">Display order</Label>
                    <Input
                      id="plan-order"
                      type="number"
                      value={editing.display_order}
                      onChange={(e) => setEditing({ ...editing, display_order: e.target.value })}
                    />
                  </div>
                  <div className="flex items-center gap-2 pb-2">
                    <Switch
                      checked={editing.enabled}
                      onCheckedChange={(checked) => setEditing({ ...editing, enabled: checked })}
                      id="plan-enabled"
                    />
                    <Label htmlFor="plan-enabled">Enabled for checkout</Label>
                  </div>
                </div>
              </div>
              <DialogFooter>
                <Button variant="outline" onClick={() => setEditing(null)}>Cancel</Button>
                <Button loading={saveMutation.isPending} onClick={() => saveMutation.mutate(editing)}>
                  Save plan
                </Button>
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}
