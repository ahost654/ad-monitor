import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { toast } from 'sonner'
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import {
  Copy,
  Eye,
  EyeOff,
  Pause,
  Pencil,
  Play,
  RefreshCw,
  ShieldAlert,
  Trash2,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input, Label } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { SecurityRuleBuilder, type RuleFormPayload } from '@/components/security-rule-builder'
import { StatCard } from '@/components/stat-card'
import { StatusBadge } from '@/components/status-badge'
import { Switch } from '@/components/ui/switch'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { apiRequest, ApiError } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import type { Campaign, CampaignIntegration, CampaignStats, DimensionBucket, SecurityEventEntry, SecurityRule } from '@/types/api'

const urlRule = z
  .string()
  .trim()
  .url('Enter a valid URL starting with https:// or http://')
  .refine((v) => /^https?:\/\//i.test(v), 'Only http and https URLs are allowed')

const editSchema = z.object({
  website_url: urlRule,
  destination_url: urlRule,
})

function isoDateDaysAgo(days: number): string {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() - days)
  return d.toISOString().slice(0, 10)
}

function DimensionList({ title, items }: { title: string; items: DimensionBucket[] }) {
  const total = items.reduce((acc, i) => acc + i.visits, 0) || 1
  return (
    <Card>
      <CardHeader className="pb-3">
        <CardTitle className="text-sm">{title}</CardTitle>
      </CardHeader>
      <CardContent>
        {items.length === 0 ? (
          <p className="text-xs text-muted-foreground py-3">No recorded traffic yet.</p>
        ) : (
          <div className="space-y-2.5">
            {items.map((item) => {
              const pct = Math.round((item.visits / total) * 100)
              return (
                <div key={item.value} className="space-y-1">
                  <div className="flex items-center justify-between text-xs">
                    <span className="font-medium text-foreground capitalize">{item.value}</span>
                    <span className="tabular-nums text-muted-foreground">
                      {item.visits.toLocaleString('en-US')} ({pct}%)
                    </span>
                  </div>
                  <div className="h-1.5 w-full overflow-hidden rounded-full bg-elevated">
                    <div className="h-full rounded-full bg-primary" style={{ width: `${pct}%` }} />
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </CardContent>
    </Card>
  )
}

export default function CampaignDetailPage() {
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [rangeDays, setRangeDays] = useState<7 | 30 | 90>(30)
  const [editOpen, setEditOpen] = useState(false)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [rotateOpen, setRotateOpen] = useState(false)
  const [showSecret, setShowSecret] = useState(false)

  const from = isoDateDaysAgo(rangeDays)
  const to = isoDateDaysAgo(0)

  const campaignQuery = useQuery<Campaign>({
    queryKey: ['campaign', id],
    queryFn: () => apiRequest<Campaign>(`/api/v1/campaigns/${id}`),
    enabled: Boolean(id),
  })

  const statsQuery = useQuery<CampaignStats>({
    queryKey: ['campaign', id, 'stats', from, to],
    queryFn: () => apiRequest<CampaignStats>(`/api/v1/campaigns/${id}/stats?from=${from}&to=${to}`),
    enabled: Boolean(id),
  })

  const integrationQuery = useQuery<CampaignIntegration>({
    queryKey: ['campaign', id, 'integration'],
    queryFn: () => apiRequest<CampaignIntegration>(`/api/v1/campaigns/${id}/integration`),
    enabled: Boolean(id),
  })

  const securityEventsQuery = useQuery<SecurityEventEntry[]>({
    queryKey: ['campaign', id, 'security-events'],
    queryFn: () => apiRequest<SecurityEventEntry[]>(`/api/v1/campaigns/${id}/security-events?limit=25`),
    enabled: Boolean(id),
  })

  const securityRulesQuery = useQuery<SecurityRule[]>({
    queryKey: ['campaign', id, 'security-rules'],
    queryFn: () => apiRequest<SecurityRule[]>(`/api/v1/campaigns/${id}/security-rules`),
    enabled: Boolean(id),
  })

  const createCampRuleMutation = useMutation({
    mutationFn: (payload: RuleFormPayload) =>
      apiRequest<SecurityRule>(`/api/v1/campaigns/${id}/security-rules`, {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['campaign', id, 'security-rules'] })
      toast.success('Campaign security policy saved')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to save security rule'),
  })

  const toggleCampRuleMutation = useMutation({
    mutationFn: (rule: SecurityRule) =>
      apiRequest(`/api/v1/campaigns/${id}/security-rules/${rule.id}`, {
        method: 'PATCH',
        body: JSON.stringify({
          name: rule.name,
          description: rule.description,
          action: rule.action,
          logic_operator: rule.logic_operator,
          conditions: rule.conditions,
          priority: rule.priority,
          enabled: !rule.enabled,
          denial_reason: rule.denial_reason,
        }),
      }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['campaign', id, 'security-rules'] }),
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to update rule'),
  })

  const deleteCampRuleMutation = useMutation({
    mutationFn: (ruleId: string) =>
      apiRequest(`/api/v1/campaigns/${id}/security-rules/${ruleId}`, { method: 'DELETE' }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['campaign', id, 'security-rules'] })
      toast.success('Campaign rule deleted')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to delete rule'),
  })

  const editForm = useForm<z.infer<typeof editSchema>>({
    resolver: zodResolver(editSchema),
  })

  const openEdit = () => {
    if (!campaignQuery.data) return
    editForm.reset({
      website_url: campaignQuery.data.website_url,
      destination_url: campaignQuery.data.destination_url,
    })
    setEditOpen(true)
  }

  const updateMutation = useMutation({
    mutationFn: (values: z.infer<typeof editSchema>) =>
      apiRequest<Campaign>(`/api/v1/campaigns/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(values),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['campaign', id] })
      queryClient.invalidateQueries({ queryKey: ['campaign', id, 'integration'] })
      queryClient.invalidateQueries({ queryKey: ['campaigns'] })
      setEditOpen(false)
      toast.success('Campaign URLs updated')
    },
    onError: (err) => {
      toast.error(err instanceof ApiError ? err.message : 'Unable to update campaign')
    },
  })

  const statusMutation = useMutation({
    mutationFn: (action: 'pause' | 'resume') =>
      apiRequest(`/api/v1/campaigns/${id}/${action}`, { method: 'POST' }),
    onSuccess: (_, action) => {
      queryClient.invalidateQueries({ queryKey: ['campaign', id] })
      queryClient.invalidateQueries({ queryKey: ['campaigns'] })
      queryClient.invalidateQueries({ queryKey: ['dashboard'] })
      toast.success(action === 'pause' ? 'Campaign paused' : 'Campaign resumed')
    },
    onError: (err) => {
      toast.error(err instanceof ApiError ? err.message : 'Unable to change status')
    },
  })

  const rotateMutation = useMutation({
    mutationFn: () => apiRequest(`/api/v1/campaigns/${id}/rotate-credentials`, { method: 'POST' }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['campaign', id, 'integration'] })
      setRotateOpen(false)
      setShowSecret(true)
      toast.success('Integration credentials rotated. Update your website snippet.')
    },
    onError: (err) => {
      toast.error(err instanceof ApiError ? err.message : 'Unable to rotate credentials')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: () => apiRequest(`/api/v1/campaigns/${id}`, { method: 'DELETE' }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['campaigns'] })
      queryClient.invalidateQueries({ queryKey: ['dashboard'] })
      toast.success('Campaign deleted')
      navigate('/app/campaigns')
    },
    onError: (err) => {
      toast.error(err instanceof ApiError ? err.message : 'Unable to delete campaign')
    },
  })

  const copyValue = async (text: string, label: string) => {
    await navigator.clipboard.writeText(text)
    toast.success(`${label} copied`)
  }

  if (campaignQuery.isLoading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-12 w-72" />
        <div className="grid gap-4 sm:grid-cols-3">
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
        </div>
        <Skeleton className="h-72" />
      </div>
    )
  }

  if (campaignQuery.isError || !campaignQuery.data) {
    return (
      <ErrorState
        title="Campaign unavailable"
        message={campaignQuery.error instanceof Error ? campaignQuery.error.message : 'Campaign not found.'}
        onRetry={() => campaignQuery.refetch()}
      />
    )
  }

  const campaign = campaignQuery.data
  const stats = statsQuery.data
  const integration = integrationQuery.data

  return (
    <div className="space-y-6">
      <PageHeader
        title={campaign.name}
        description={`Created ${formatDateTime(campaign.created_at)} · Public ID ${campaign.public_id}`}
        breadcrumbs={[
          { label: 'Overview', to: '/app' },
          { label: 'Campaigns', to: '/app/campaigns' },
          { label: campaign.public_id },
        ]}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <StatusBadge status={campaign.status} />
            <Button type="button" variant="outline" size="sm" onClick={openEdit}>
              <Pencil className="h-3.5 w-3.5" aria-hidden="true" />
              Edit URLs
            </Button>
            {campaign.status === 'active' && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                loading={statusMutation.isPending}
                onClick={() => statusMutation.mutate('pause')}
              >
                <Pause className="h-3.5 w-3.5" aria-hidden="true" />
                Pause
              </Button>
            )}
            {campaign.status === 'paused' && (
              <Button
                type="button"
                size="sm"
                loading={statusMutation.isPending}
                onClick={() => statusMutation.mutate('resume')}
              >
                <Play className="h-3.5 w-3.5" aria-hidden="true" />
                Resume
              </Button>
            )}
            <Button type="button" variant="destructive" size="sm" onClick={() => setDeleteOpen(true)}>
              <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
              Delete
            </Button>
          </div>
        }
      />

      {campaign.status === 'suspended' && (
        <div role="alert" className="flex items-center gap-2.5 rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-xs text-destructive">
          <ShieldAlert className="h-4 w-4 shrink-0" aria-hidden="true" />
          <span>This campaign was suspended by an administrator. Contact support for details.</span>
        </div>
      )}

      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardContent className="p-5 space-y-1">
            <span className="text-xs font-medium text-muted-foreground">Website URL</span>
            <p className="truncate font-mono text-xs text-foreground" title={campaign.website_url}>
              {campaign.website_url}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-5 space-y-1">
            <span className="text-xs font-medium text-muted-foreground">Destination URL</span>
            <p className="truncate font-mono text-xs text-foreground" title={campaign.destination_url}>
              {campaign.destination_url}
            </p>
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <StatCard label="Total visits" value={(stats?.visits ?? campaign.visits).toLocaleString('en-US')} loading={statsQuery.isLoading} />
        <StatCard label="Destination redirects" value={(stats?.destination_visits ?? 0).toLocaleString('en-US')} loading={statsQuery.isLoading} />
        <StatCard label="Abuse-filtered requests" value={(stats?.blocked ?? 0).toLocaleString('en-US')} loading={statsQuery.isLoading} />
      </div>

      <Tabs defaultValue="analytics">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <TabsList>
            <TabsTrigger value="analytics">Traffic Analytics</TabsTrigger>
            <TabsTrigger value="security">Security &amp; Access Control</TabsTrigger>
            <TabsTrigger value="installation">Installation</TabsTrigger>
          </TabsList>
          <div className="flex items-center gap-1.5" role="group" aria-label="Date range">
            {([7, 30, 90] as const).map((days) => (
              <Button
                key={days}
                type="button"
                size="sm"
                variant={rangeDays === days ? 'default' : 'outline'}
                onClick={() => setRangeDays(days)}
              >
                {days}d
              </Button>
            ))}
          </div>
        </div>

        <TabsContent value="analytics" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Daily Traffic ({rangeDays} days)</CardTitle>
              <CardDescription>Total visits compared with destination redirects.</CardDescription>
            </CardHeader>
            <CardContent>
              {statsQuery.isLoading ? (
                <Skeleton className="h-64 w-full" />
              ) : (stats?.daily?.length ?? 0) === 0 ? (
                <div className="flex h-56 items-center justify-center rounded-md border border-dashed border-border text-xs text-muted-foreground">
                  No aggregated traffic recorded for this date range yet.
                </div>
              ) : (
                <div className="h-64 w-full">
                  <ResponsiveContainer width="100%" height="100%">
                    <AreaChart data={stats?.daily ?? []} margin={{ top: 8, right: 12, left: 0, bottom: 0 }}>
                      <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" vertical={false} />
                      <XAxis dataKey="bucket" tick={{ fontSize: 11, fill: 'var(--muted-foreground)' }} tickLine={false} axisLine={false} />
                      <YAxis tick={{ fontSize: 11, fill: 'var(--muted-foreground)' }} tickLine={false} axisLine={false} allowDecimals={false} />
                      <Tooltip
                        contentStyle={{
                          backgroundColor: 'var(--popover)',
                          borderColor: 'var(--border)',
                          borderRadius: '8px',
                          fontSize: '12px',
                          color: 'var(--popover-foreground)',
                        }}
                      />
                      <Area
                        type="monotone"
                        dataKey="visits"
                        name="Total visits"
                        stroke="var(--primary)"
                        fill="var(--primary)"
                        fillOpacity={0.14}
                        strokeWidth={2}
                      />
                      <Area
                        type="monotone"
                        dataKey="destination_visits"
                        name="Destination redirects"
                        stroke="var(--success)"
                        fill="var(--success)"
                        fillOpacity={0.12}
                        strokeWidth={2}
                      />
                    </AreaChart>
                  </ResponsiveContainer>
                </div>
              )}
            </CardContent>
          </Card>

          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
            <DimensionList title="Top Countries (GeoIP)" items={stats?.countries ?? []} />
            <DimensionList title="Devices (10 classes)" items={stats?.devices ?? []} />
            <DimensionList title="Browsers" items={stats?.browsers ?? []} />
            <DimensionList title="IP Versions" items={stats?.ip_versions ?? []} />
          </div>

          {stats?.security_summary && (
            <div className="grid gap-4 sm:grid-cols-5">
              <StatCard label="Bots Classified" value={stats.security_summary.bots.toLocaleString('en-US')} />
              <StatCard label="Proxies Detected" value={stats.security_summary.proxies.toLocaleString('en-US')} />
              <StatCard label="Empty User-Agent" value={stats.security_summary.empty_ua.toLocaleString('en-US')} />
              <StatCard label="Suspicious UA" value={stats.security_summary.suspicious_ua.toLocaleString('en-US')} />
              <StatCard label="Access Denied (403)" value={stats.security_summary.denied.toLocaleString('en-US')} />
            </div>
          )}
        </TabsContent>

        <TabsContent value="security" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Campaign Access-Control Policies (AND / OR)</CardTitle>
              <CardDescription>
                Add transparent security rules for this campaign across device, GeoIP country, IPv4/IPv6, bot, proxy, empty UA, suspicious UA, and protected subdirectory paths. Global platform rules also appear below.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
              <SecurityRuleBuilder
                onSubmit={(payload) => createCampRuleMutation.mutate(payload)}
                submitting={createCampRuleMutation.isPending}
                submitLabel="Add Campaign Rule"
              />

              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Scope</TableHead>
                    <TableHead>Rule</TableHead>
                    <TableHead>Action</TableHead>
                    <TableHead>Logic</TableHead>
                    <TableHead>Enabled</TableHead>
                    <TableHead className="text-right">Remove</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {(securityRulesQuery.data ?? []).length === 0 ? (
                    <TableRow>
                      <TableCell colSpan={6} className="text-center text-xs text-muted-foreground py-6">
                        No security policy rules active for this campaign yet.
                      </TableCell>
                    </TableRow>
                  ) : (
                    securityRulesQuery.data?.map((rule) => {
                      const isGlobal = !rule.campaign_id
                      return (
                        <TableRow key={rule.id}>
                          <TableCell className="text-xs font-mono">{isGlobal ? 'Global' : 'Campaign'}</TableCell>
                          <TableCell>
                            <div className="text-xs font-medium text-foreground">{rule.name}</div>
                            {rule.denial_reason && <div className="text-[11px] text-muted-foreground">{rule.denial_reason}</div>}
                          </TableCell>
                          <TableCell><StatusBadge status={rule.action} /></TableCell>
                          <TableCell className="font-mono text-xs">{rule.logic_operator}</TableCell>
                          <TableCell>
                            <Switch
                              checked={rule.enabled}
                              disabled={isGlobal}
                              onCheckedChange={() => toggleCampRuleMutation.mutate(rule)}
                              aria-label={`Toggle ${rule.name}`}
                            />
                          </TableCell>
                          <TableCell className="text-right">
                            {!isGlobal && (
                              <Button
                                variant="ghost"
                                size="icon-sm"
                                onClick={() => deleteCampRuleMutation.mutate(rule.id)}
                                aria-label={`Delete ${rule.name}`}
                              >
                                <Trash2 className="h-4 w-4 text-destructive" aria-hidden="true" />
                              </Button>
                            )}
                          </TableCell>
                        </TableRow>
                      )
                    })
                  )}
                </TableBody>
              </Table>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Recent Classified Requests &amp; Denials</CardTitle>
              <CardDescription>Matched security rules, denial reasons, and classification signals (no raw IP addresses stored).</CardDescription>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Time</TableHead>
                    <TableHead>Path</TableHead>
                    <TableHead>Classification</TableHead>
                    <TableHead>Decision / Rule</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {(securityEventsQuery.data ?? []).length === 0 ? (
                    <TableRow>
                      <TableCell colSpan={4} className="text-center text-xs text-muted-foreground py-6">
                        No requests recorded yet.
                      </TableCell>
                    </TableRow>
                  ) : (
                    securityEventsQuery.data?.map((ev) => (
                      <TableRow key={ev.id}>
                        <TableCell className="text-xs text-muted-foreground whitespace-nowrap">{formatDateTime(ev.occurred_at)}</TableCell>
                        <TableCell className="font-mono text-xs">{ev.request_path || '/'}</TableCell>
                        <TableCell className="text-xs">
                          <span className="uppercase font-mono">{ev.country || '—'}</span> · {ev.device} · {ev.ip_version}
                          {ev.is_bot ? ' · Bot' : ''}
                          {ev.is_proxy ? ' · Proxy' : ''}
                          {ev.is_empty_ua ? ' · Empty UA' : ''}
                        </TableCell>
                        <TableCell className="text-xs">
                          <div className="font-medium">{ev.matched_rule_name || ev.kind}</div>
                          {ev.denial_reason && <div className="text-[11px] text-muted-foreground">{ev.denial_reason}</div>}
                        </TableCell>
                      </TableRow>
                    ))
                  )}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="installation">
          <Card>
            <CardHeader>
              <CardTitle>PHP Website Integration</CardTitle>
              <CardDescription>
                Place <code className="font-mono text-xs">atm-monitor.php</code> on your website and include this snippet before output starts. Your original page keeps serving automatically if the campaign pauses or the API is unreachable.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-5">
              {integrationQuery.isLoading ? (
                <Skeleton className="h-40 w-full" />
              ) : integration ? (
                <>
                  <div className="grid gap-4 sm:grid-cols-2">
                    <div className="space-y-1.5">
                      <span className="text-xs font-medium text-muted-foreground">Key ID</span>
                      <div className="flex items-center gap-2">
                        <code className="flex-1 truncate rounded-md border border-border bg-elevated px-3 py-2 font-mono text-xs text-foreground">
                          {integration.key_id}
                        </code>
                        <Button type="button" variant="outline" size="sm" onClick={() => copyValue(integration.key_id, 'Key ID')}>
                          <Copy className="h-3.5 w-3.5" aria-hidden="true" />
                        </Button>
                      </div>
                    </div>
                    <div className="space-y-1.5">
                      <span className="text-xs font-medium text-muted-foreground">Signing Secret</span>
                      <div className="flex items-center gap-2">
                        <code className="flex-1 truncate rounded-md border border-border bg-elevated px-3 py-2 font-mono text-xs text-foreground">
                          {showSecret ? integration.secret : `••••••••••••${integration.secret_hint}`}
                        </code>
                        <Button
                          type="button"
                          variant="outline"
                          size="sm"
                          onClick={() => setShowSecret((v) => !v)}
                          aria-label={showSecret ? 'Hide signing secret' : 'Reveal signing secret'}
                        >
                          {showSecret ? <EyeOff className="h-3.5 w-3.5" aria-hidden="true" /> : <Eye className="h-3.5 w-3.5" aria-hidden="true" />}
                        </Button>
                        <Button type="button" variant="outline" size="sm" onClick={() => copyValue(integration.secret, 'Signing secret')}>
                          <Copy className="h-3.5 w-3.5" aria-hidden="true" />
                        </Button>
                      </div>
                    </div>
                  </div>

                  <div className="space-y-2">
                    <div className="flex items-center justify-between">
                      <span className="text-xs font-medium text-muted-foreground">PHP Snippet</span>
                      <Button type="button" variant="outline" size="sm" onClick={() => copyValue(integration.snippet, 'PHP snippet')}>
                        <Copy className="h-3.5 w-3.5" aria-hidden="true" />
                        Copy snippet
                      </Button>
                    </div>
                    <pre className="overflow-x-auto rounded-md border border-border bg-elevated p-4 font-mono text-xs text-foreground leading-relaxed">
                      {integration.snippet}
                    </pre>
                  </div>

                  <div className="flex items-center justify-between border-t border-border pt-4">
                    <p className="text-xs text-muted-foreground">
                      Rotating credentials immediately invalidates the previous secret.
                    </p>
                    <Button type="button" variant="outline" size="sm" onClick={() => setRotateOpen(true)}>
                      <RefreshCw className="h-3.5 w-3.5" aria-hidden="true" />
                      Rotate credentials
                    </Button>
                  </div>
                </>
              ) : null}
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      {/* Edit URLs Dialog */}
      <Dialog open={editOpen} onOpenChange={setEditOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Edit Campaign URLs</DialogTitle>
            <DialogDescription>Update the connected website or destination URL.</DialogDescription>
          </DialogHeader>
          <form onSubmit={editForm.handleSubmit((v) => updateMutation.mutate(v))} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="edit-website">Website URL</Label>
              <Input id="edit-website" type="url" {...editForm.register('website_url')} />
              {editForm.formState.errors.website_url && (
                <p className="text-xs text-destructive">{editForm.formState.errors.website_url.message}</p>
              )}
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="edit-destination">Destination URL</Label>
              <Input id="edit-destination" type="url" {...editForm.register('destination_url')} />
              {editForm.formState.errors.destination_url && (
                <p className="text-xs text-destructive">{editForm.formState.errors.destination_url.message}</p>
              )}
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setEditOpen(false)}>
                Cancel
              </Button>
              <Button type="submit" loading={updateMutation.isPending}>
                Save changes
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={rotateOpen}
        onOpenChange={setRotateOpen}
        title="Rotate integration credentials?"
        description="Your current PHP snippet will stop authenticating until you update it with the new secret."
        confirmLabel="Rotate credentials"
        destructive
        loading={rotateMutation.isPending}
        onConfirm={() => rotateMutation.mutate()}
      />

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="Delete campaign?"
        description="This permanently stops routing for this campaign and removes it from your active workspace."
        confirmLabel="Delete campaign"
        destructive
        loading={deleteMutation.isPending}
        onConfirm={() => deleteMutation.mutate()}
      />
    </div>
  )
}
