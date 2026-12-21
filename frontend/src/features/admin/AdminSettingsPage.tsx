import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Plus, Shield, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input, Label, Textarea } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, ApiError } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import type { AdminSettings, IPImportRecord, IPListEntry } from '@/types/api'

export default function AdminSettingsPage() {
  const queryClient = useQueryClient()
  const [draft, setDraft] = useState<Partial<{
    app_name: string
    support_email: string
    retention_days: number
    invoice_ttl_minutes: number
    login_rate_limit: number
    integration_rate_limit: number
    maintenance_mode: boolean
    bot_protection_enabled: boolean
  }>>({})
  const [listType, setListType] = useState<'block' | 'allow' | 'proxy'>('block')
  const [ipImportText, setIpImportText] = useState('')
  const [deleteTarget, setDeleteTarget] = useState<{ list: 'block' | 'allow' | 'proxy'; entry: IPListEntry } | null>(null)

  const settingsQuery = useQuery<AdminSettings>({
    queryKey: ['admin', 'settings'],
    queryFn: () => apiRequest<AdminSettings>('/api/v1/admin/settings'),
  })

  const formState = {
    app_name: draft.app_name ?? String(settingsQuery.data?.app_name ?? 'Ad Traffic Monitor'),
    support_email: draft.support_email ?? String(settingsQuery.data?.support_email ?? 'support@example.com'),
    retention_days: draft.retention_days ?? Number(settingsQuery.data?.retention_days ?? 30),
    invoice_ttl_minutes: draft.invoice_ttl_minutes ?? Number(settingsQuery.data?.invoice_ttl_minutes ?? 60),
    login_rate_limit: draft.login_rate_limit ?? Number(settingsQuery.data?.login_rate_limit ?? 10),
    integration_rate_limit: draft.integration_rate_limit ?? Number(settingsQuery.data?.integration_rate_limit ?? 120),
    maintenance_mode: draft.maintenance_mode ?? Boolean(settingsQuery.data?.maintenance_mode ?? false),
    bot_protection_enabled: draft.bot_protection_enabled ?? Boolean(settingsQuery.data?.bot_protection_enabled ?? true),
  }
  const setFormState = (next: typeof formState) => setDraft(next)

  const blocklistQuery = useQuery<IPListEntry[]>({
    queryKey: ['admin', 'abuse', 'block'],
    queryFn: () => apiRequest<IPListEntry[]>('/api/v1/admin/abuse/blocklist'),
  })

  const allowlistQuery = useQuery<IPListEntry[]>({
    queryKey: ['admin', 'abuse', 'allow'],
    queryFn: () => apiRequest<IPListEntry[]>('/api/v1/admin/abuse/allowlist'),
  })

  const proxylistQuery = useQuery<IPListEntry[]>({
    queryKey: ['admin', 'abuse', 'proxy'],
    queryFn: () => apiRequest<IPListEntry[]>('/api/v1/admin/abuse/proxylist'),
  })

  const importsQuery = useQuery<IPImportRecord[]>({
    queryKey: ['admin', 'abuse', 'imports'],
    queryFn: () => apiRequest<IPImportRecord[]>('/api/v1/admin/abuse/imports'),
  })

  const saveSettingsMutation = useMutation({
    mutationFn: () =>
      apiRequest('/api/v1/admin/settings', {
        method: 'PUT',
        body: JSON.stringify(formState),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'settings'] })
      queryClient.invalidateQueries({ queryKey: ['public-settings'] })
      toast.success('Global settings saved')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to save settings'),
  })

  const importIpMutation = useMutation({
    mutationFn: () =>
      apiRequest<{ inserted: number; duplicates: number; invalid: number }>('/api/v1/admin/abuse/import', {
        method: 'POST',
        body: JSON.stringify({ list: listType, text: ipImportText }),
      }),
    onSuccess: (res) => {
      setIpImportText('')
      queryClient.invalidateQueries({ queryKey: ['admin', 'abuse'] })
      toast.success(`Imported ${res.inserted} (${res.duplicates} duplicates, ${res.invalid} invalid)`)
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Import failed'),
  })

  const deleteIpMutation = useMutation({
    mutationFn: ({ list, id }: { list: 'block' | 'allow' | 'proxy'; id: string }) =>
      apiRequest(`/api/v1/admin/abuse/${list}/${id}`, { method: 'DELETE' }),
    onSuccess: () => {
      setDeleteTarget(null)
      queryClient.invalidateQueries({ queryKey: ['admin', 'abuse'] })
      toast.success('Entry removed')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to remove entry'),
  })

  const activeEntries =
    listType === 'block'
      ? (blocklistQuery.data ?? [])
      : listType === 'allow'
        ? (allowlistQuery.data ?? [])
        : (proxylistQuery.data ?? [])

  return (
    <div className="space-y-6">
      <PageHeader
        title="Global Settings"
        description="Configure platform branding, rate limits, data retention, maintenance mode, and abuse-prevention IP lists."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'Global Settings' }]}
      />

      <Tabs defaultValue="service">
        <TabsList>
          <TabsTrigger value="service">Service & Security</TabsTrigger>
          <TabsTrigger value="abuse">Abuse Prevention (IP & CIDR)</TabsTrigger>
          <TabsTrigger value="payments">Payment Posture</TabsTrigger>
        </TabsList>

        <TabsContent value="service">
          {settingsQuery.isLoading ? (
            <Skeleton className="h-72 w-full" />
          ) : settingsQuery.isError ? (
            <ErrorState message={settingsQuery.error.message} onRetry={() => settingsQuery.refetch()} />
          ) : (
            <Card>
              <CardHeader>
                <CardTitle>Service & Rate-Limit Configuration</CardTitle>
                <CardDescription>Changes take effect immediately across API and worker services.</CardDescription>
              </CardHeader>
              <CardContent className="space-y-5">
                <div className="grid gap-4 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label htmlFor="set-app-name">Application Name</Label>
                    <Input
                      id="set-app-name"
                      value={formState.app_name}
                      onChange={(e) => setFormState({ ...formState, app_name: e.target.value })}
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="set-support">Support Email</Label>
                    <Input
                      id="set-support"
                      type="email"
                      value={formState.support_email}
                      onChange={(e) => setFormState({ ...formState, support_email: e.target.value })}
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="set-retention">Raw Event Retention (days)</Label>
                    <Input
                      id="set-retention"
                      type="number"
                      min={1}
                      max={365}
                      value={formState.retention_days}
                      onChange={(e) => setFormState({ ...formState, retention_days: Number(e.target.value) })}
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="set-ttl">Invoice TTL (minutes)</Label>
                    <Input
                      id="set-ttl"
                      type="number"
                      min={10}
                      max={1440}
                      value={formState.invoice_ttl_minutes}
                      onChange={(e) => setFormState({ ...formState, invoice_ttl_minutes: Number(e.target.value) })}
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="set-login-rl">Login Rate Limit (per minute)</Label>
                    <Input
                      id="set-login-rl"
                      type="number"
                      min={1}
                      value={formState.login_rate_limit}
                      onChange={(e) => setFormState({ ...formState, login_rate_limit: Number(e.target.value) })}
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="set-int-rl">Integration Rate Limit (per min / campaign)</Label>
                    <Input
                      id="set-int-rl"
                      type="number"
                      min={1}
                      value={formState.integration_rate_limit}
                      onChange={(e) => setFormState({ ...formState, integration_rate_limit: Number(e.target.value) })}
                    />
                  </div>
                </div>

                <div className="flex items-center justify-between rounded-md border border-border bg-elevated/40 p-4">
                  <div>
                    <p className="text-sm font-medium text-foreground">Global Bot Protection (Default HTTP 403)</p>
                    <p className="text-xs text-muted-foreground">
                      Block detected bots by default across all campaigns while exempting verified Google &amp; Facebook crawlers via IP ownership.
                    </p>
                  </div>
                  <Switch
                    checked={formState.bot_protection_enabled}
                    onCheckedChange={(checked) => setFormState({ ...formState, bot_protection_enabled: checked })}
                    aria-label="Toggle global bot protection"
                  />
                </div>

                <div className="flex items-center justify-between rounded-md border border-border bg-elevated/40 p-4">
                  <div>
                    <p className="text-sm font-medium text-foreground">Maintenance Mode</p>
                    <p className="text-xs text-muted-foreground">
                      Temporarily restrict customer API routes while keeping administrator tools accessible.
                    </p>
                  </div>
                  <Switch
                    checked={formState.maintenance_mode}
                    onCheckedChange={(checked) => setFormState({ ...formState, maintenance_mode: checked })}
                    aria-label="Toggle maintenance mode"
                  />
                </div>

                <Button type="button" loading={saveSettingsMutation.isPending} onClick={() => saveSettingsMutation.mutate()}>
                  Save settings
                </Button>
              </CardContent>
            </Card>
          )}
        </TabsContent>

        <TabsContent value="abuse" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Shield className="h-4 w-4 text-primary" aria-hidden="true" />
                IPv4, IPv6 & CIDR Abuse Lists
              </CardTitle>
              <CardDescription>
                Allowlist entries take precedence over blocklist entries. Lists are applied solely for security and abuse prevention, never for review evasion.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex gap-2">
                <Button
                  type="button"
                  size="sm"
                  variant={listType === 'block' ? 'default' : 'outline'}
                  onClick={() => setListType('block')}
                >
                  Blocklist ({blocklistQuery.data?.length ?? 0})
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant={listType === 'allow' ? 'default' : 'outline'}
                  onClick={() => setListType('allow')}
                >
                  Allowlist ({allowlistQuery.data?.length ?? 0})
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant={listType === 'proxy' ? 'default' : 'outline'}
                  onClick={() => setListType('proxy')}
                >
                  Proxy / VPN CIDRs ({proxylistQuery.data?.length ?? 0})
                </Button>
              </div>

              <div className="space-y-2">
                <Label htmlFor="ip-bulk">Bulk Import ({listType === 'block' ? 'Blocklist' : listType === 'allow' ? 'Allowlist' : 'Proxy / VPN CIDR List'})</Label>
                <Textarea
                  id="ip-bulk"
                  value={ipImportText}
                  onChange={(e) => setIpImportText(e.target.value)}
                  placeholder={'203.0.113.0/24\n2001:db8::/32\n198.51.100.14'}
                  className="font-mono text-xs"
                />
                <Button
                  type="button"
                  size="sm"
                  loading={importIpMutation.isPending}
                  onClick={() => importIpMutation.mutate()}
                >
                  <Plus className="h-3.5 w-3.5" aria-hidden="true" />
                  Import entries
                </Button>
              </div>
            </CardContent>
          </Card>

          <Card>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>CIDR / IP</TableHead>
                  <TableHead>Added</TableHead>
                  <TableHead className="text-right">Remove</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {activeEntries.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={3} className="text-center text-xs text-muted-foreground py-8">
                      No entries in the {listType}list.
                    </TableCell>
                  </TableRow>
                ) : (
                  activeEntries.map((entry) => (
                    <TableRow key={entry.id}>
                      <TableCell className="font-mono text-xs text-foreground">{entry.cidr}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{formatDateTime(entry.created_at)}</TableCell>
                      <TableCell className="text-right">
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          onClick={() => setDeleteTarget({ list: listType, entry })}
                          aria-label={`Delete ${entry.cidr}`}
                        >
                          <Trash2 className="h-4 w-4 text-destructive" aria-hidden="true" />
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </Card>

          {(importsQuery.data?.length ?? 0) > 0 && (
            <Card>
              <CardHeader>
                <CardTitle className="text-sm">Import History</CardTitle>
              </CardHeader>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>List</TableHead>
                    <TableHead className="text-right">Inserted</TableHead>
                    <TableHead className="text-right">Duplicates</TableHead>
                    <TableHead className="text-right">Invalid</TableHead>
                    <TableHead>Date</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {importsQuery.data?.map((imp) => (
                    <TableRow key={imp.id}>
                      <TableCell className="capitalize">{imp.list_type}list</TableCell>
                      <TableCell className="text-right tabular-nums">{imp.inserted}</TableCell>
                      <TableCell className="text-right tabular-nums text-muted-foreground">{imp.duplicates}</TableCell>
                      <TableCell className="text-right tabular-nums text-muted-foreground">{imp.invalid}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{formatDateTime(imp.created_at)}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </Card>
          )}
        </TabsContent>

        <TabsContent value="payments">
          <Card>
            <CardHeader>
              <CardTitle>Payment & Wallet Environment Posture</CardTitle>
              <CardDescription>Read-only runtime payment configuration from server environment.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-3 text-sm">
              <div className="flex items-center justify-between border-b border-border pb-3">
                <span className="text-muted-foreground">Payment Provider</span>
                <StatusBadge
                  status={settingsQuery.data?.payment_provider === 'simulated' ? 'pending' : 'active'}
                  label={settingsQuery.data?.payment_provider ?? '—'}
                />
              </div>
              <div className="flex items-center justify-between border-b border-border pb-3">
                <span className="text-muted-foreground">Wallet Provider</span>
                <span className="uppercase font-mono text-xs">{settingsQuery.data?.wallet_provider ?? '—'}</span>
              </div>
              <div className="flex items-center justify-between border-b border-border pb-3">
                <span className="text-muted-foreground">Treasury Address Configured</span>
                <span>{settingsQuery.data?.treasury_configured ? 'Yes' : 'No'}</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">Automatic Fund Sweep</span>
                <StatusBadge status="paused" label="Disabled (Safe)" />
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => { if (!open) setDeleteTarget(null) }}
        title="Remove IP entry?"
        description={`Remove ${deleteTarget?.entry.cidr ?? ''} from the ${deleteTarget?.list ?? ''}list?`}
        confirmLabel="Remove"
        destructive
        loading={deleteIpMutation.isPending}
        onConfirm={() => {
          if (deleteTarget) deleteIpMutation.mutate({ list: deleteTarget.list, id: deleteTarget.entry.id })
        }}
      />
    </div>
  )
}
