import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Bot, Pencil, Shield, ShieldAlert, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input, Label } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { SecurityRuleBuilder, type RuleFormPayload } from '@/components/security-rule-builder'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, ApiError } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import type { SecurityEventEntry, SecurityRule, SuspiciousUARule } from '@/types/api'

function summarizeConditions(rule: SecurityRule): string {
  const parts = (rule.conditions?.conditions ?? []).map((c) => {
    const rhs = c.values && c.values.length > 0 ? c.values.join(', ') : (c.value ?? '')
    return `${c.field} ${c.operator.toUpperCase()} ${rhs}`
  })
  return parts.join(` ${rule.logic_operator} `)
}

export default function AdminSecurityPage() {
  const queryClient = useQueryClient()
  const [deniedOnly, setDeniedOnly] = useState(true)
  const [editingRule, setEditingRule] = useState<SecurityRule | null>(null)

  const [uaName, setUaName] = useState('')
  const [uaPattern, setUaPattern] = useState('')
  const [uaMatchType, setUaMatchType] = useState<'contains' | 'prefix' | 'suffix' | 'exact' | 'regex'>('contains')
  const [uaCaseSensitive, setUaCaseSensitive] = useState(false)

  const rulesQuery = useQuery<SecurityRule[]>({
    queryKey: ['admin', 'security', 'rules'],
    queryFn: () => apiRequest<SecurityRule[]>('/api/v1/admin/security/rules'),
  })

  const uaRulesQuery = useQuery<SuspiciousUARule[]>({
    queryKey: ['admin', 'security', 'ua-rules'],
    queryFn: () => apiRequest<SuspiciousUARule[]>('/api/v1/admin/security/ua-rules'),
  })

  const eventsQuery = useQuery<SecurityEventEntry[]>({
    queryKey: ['admin', 'security', 'events', deniedOnly],
    queryFn: () => apiRequest<SecurityEventEntry[]>(`/api/v1/admin/security/events?denied_only=${deniedOnly}&limit=50`),
  })

  const createRuleMutation = useMutation({
    mutationFn: (payload: RuleFormPayload) =>
      apiRequest<SecurityRule>('/api/v1/admin/security/rules', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'security', 'rules'] })
      toast.success('Security policy saved')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to save rule'),
  })

  const updateRuleMutation = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: RuleFormPayload }) =>
      apiRequest<SecurityRule>(`/api/v1/admin/security/rules/${id}`, {
        method: 'PATCH',
        body: JSON.stringify({
          campaign_id: editingRule?.campaign_id ?? null,
          ...payload,
        }),
      }),
    onSuccess: () => {
      setEditingRule(null)
      queryClient.invalidateQueries({ queryKey: ['admin', 'security', 'rules'] })
      toast.success('Security policy updated')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to update rule'),
  })

  const toggleRuleMutation = useMutation({
    mutationFn: (rule: SecurityRule) =>
      apiRequest(`/api/v1/admin/security/rules/${rule.id}`, {
        method: 'PATCH',
        body: JSON.stringify({
          campaign_id: rule.campaign_id ?? null,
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
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'security', 'rules'] })
      toast.success('Rule status updated')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to update rule'),
  })

  const deleteRuleMutation = useMutation({
    mutationFn: (id: string) => apiRequest(`/api/v1/admin/security/rules/${id}`, { method: 'DELETE' }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'security', 'rules'] })
      toast.success('Security rule removed')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to delete rule'),
  })

  const createUARuleMutation = useMutation({
    mutationFn: () =>
      apiRequest<SuspiciousUARule>('/api/v1/admin/security/ua-rules', {
        method: 'POST',
        body: JSON.stringify({
          name: uaName,
          pattern: uaPattern,
          match_type: uaMatchType,
          case_sensitive: uaCaseSensitive,
          enabled: true,
          description: '',
        }),
      }),
    onSuccess: () => {
      setUaName('')
      setUaPattern('')
      queryClient.invalidateQueries({ queryKey: ['admin', 'security', 'ua-rules'] })
      toast.success('Suspicious User-Agent rule created')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to save UA rule'),
  })

  const toggleUARuleMutation = useMutation({
    mutationFn: (rule: SuspiciousUARule) =>
      apiRequest(`/api/v1/admin/security/ua-rules/${rule.id}`, {
        method: 'PATCH',
        body: JSON.stringify({ ...rule, enabled: !rule.enabled }),
      }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['admin', 'security', 'ua-rules'] }),
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to update UA rule'),
  })

  const deleteUARuleMutation = useMutation({
    mutationFn: (id: string) => apiRequest(`/api/v1/admin/security/ua-rules/${id}`, { method: 'DELETE' }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'security', 'ua-rules'] })
      toast.success('UA rule removed')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to delete UA rule'),
  })

  return (
    <div className="space-y-6">
      <PageHeader
        title="Security Policies &amp; Bot Protection"
        description="Configure transparent AND/OR access-control rules, suspicious User-Agent patterns, and review access-denied logs. IPv6 traffic is never penalized by protocol alone."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'Security & Bots' }]}
      />

      <Tabs defaultValue="policies">
        <TabsList>
          <TabsTrigger value="policies">AND/OR Security Policies</TabsTrigger>
          <TabsTrigger value="ua">Suspicious User-Agent Rules</TabsTrigger>
          <TabsTrigger value="events">Access-Denied &amp; Classification Logs</TabsTrigger>
        </TabsList>

        <TabsContent value="policies" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Shield className="h-4 w-4 text-primary" aria-hidden="true" />
                Create Security Policy Rule
              </CardTitle>
              <CardDescription>
                Combine device, GeoIP country, IPv4/IPv6, CIDR, bot, proxy, empty UA, suspicious UA, and protected subdirectory path checks with AND/OR logic.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <SecurityRuleBuilder
                onSubmit={(payload) => createRuleMutation.mutate(payload)}
                submitting={createRuleMutation.isPending}
              />
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Active &amp; Configured Policy Rules</CardTitle>
              <CardDescription>Rules evaluate in ascending priority order on all direct and root requests.</CardDescription>
            </CardHeader>
            <CardContent>
              {rulesQuery.isError ? (
                <ErrorState message={rulesQuery.error.message} onRetry={() => rulesQuery.refetch()} />
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Priority</TableHead>
                      <TableHead>Rule</TableHead>
                      <TableHead>Action</TableHead>
                      <TableHead>Logic</TableHead>
                      <TableHead>Enabled</TableHead>
                      <TableHead className="text-right">Remove</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {(rulesQuery.data ?? []).length === 0 ? (
                      <TableRow>
                        <TableCell colSpan={6} className="text-center text-xs text-muted-foreground py-8">
                          No security policy rules configured yet.
                        </TableCell>
                      </TableRow>
                    ) : (
                      rulesQuery.data?.map((r) => (
                        <TableRow key={r.id}>
                          <TableCell className="tabular-nums font-mono text-xs">{r.priority}</TableCell>
                          <TableCell>
                            <div className="font-medium text-foreground">{r.name}</div>
                            {summarizeConditions(r) && (
                              <div className="font-mono text-[11px] text-primary/90">{summarizeConditions(r)}</div>
                            )}
                            {r.denial_reason && (
                              <div className="text-xs text-muted-foreground">{r.denial_reason}</div>
                            )}
                          </TableCell>
                          <TableCell><StatusBadge status={r.action} /></TableCell>
                          <TableCell className="font-mono text-xs">{r.logic_operator}</TableCell>
                          <TableCell>
                            <Switch
                              checked={r.enabled}
                              onCheckedChange={() => toggleRuleMutation.mutate(r)}
                              aria-label={`Toggle ${r.name}`}
                            />
                          </TableCell>
                          <TableCell className="text-right">
                            <div className="inline-flex items-center gap-1">
                              <Button
                                variant="ghost"
                                size="icon-sm"
                                onClick={() => setEditingRule(r)}
                                aria-label={`Edit ${r.name}`}
                              >
                                <Pencil className="h-4 w-4" aria-hidden="true" />
                              </Button>
                              <Button
                                variant="ghost"
                                size="icon-sm"
                                onClick={() => deleteRuleMutation.mutate(r.id)}
                                aria-label={`Delete ${r.name}`}
                              >
                                <Trash2 className="h-4 w-4 text-destructive" aria-hidden="true" />
                              </Button>
                            </div>
                          </TableCell>
                        </TableRow>
                      ))
                    )}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="ua" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Bot className="h-4 w-4 text-primary" aria-hidden="true" />
                Add Suspicious User-Agent Rule
              </CardTitle>
              <CardDescription>
                Matches feed into the <code className="font-mono text-xs">is_suspicious_ua</code> signal used by security policies and traffic classification.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <form
                onSubmit={(e) => {
                  e.preventDefault()
                  createUARuleMutation.mutate()
                }}
                className="grid gap-4 sm:grid-cols-4 items-end"
              >
                <div className="space-y-1.5">
                  <Label htmlFor="ua-rule-name">Rule Name</Label>
                  <Input id="ua-rule-name" required value={uaName} onChange={(e) => setUaName(e.target.value)} placeholder="e.g. Vulnerability Scanner" />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="ua-rule-type">Match Type</Label>
                  <select
                    id="ua-rule-type"
                    value={uaMatchType}
                    onChange={(e) => setUaMatchType(e.target.value as typeof uaMatchType)}
                    className="h-10 w-full rounded-md border border-border bg-input px-3 text-sm text-foreground"
                  >
                    <option value="contains">Contains</option>
                    <option value="prefix">Prefix</option>
                    <option value="suffix">Suffix</option>
                    <option value="exact">Exact</option>
                    <option value="regex">Regex</option>
                  </select>
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="ua-rule-pattern">Pattern</Label>
                  <Input id="ua-rule-pattern" required value={uaPattern} onChange={(e) => setUaPattern(e.target.value)} placeholder="sqlmap|nikto" className="font-mono text-xs" />
                </div>
                <div className="flex items-center gap-3">
                  <label className="flex items-center gap-1.5 text-xs text-muted-foreground">
                    <Switch checked={uaCaseSensitive} onCheckedChange={setUaCaseSensitive} aria-label="Case sensitive" />
                    Case
                  </label>
                  <Button type="submit" loading={createUARuleMutation.isPending}>Add rule</Button>
                </div>
              </form>
            </CardContent>
          </Card>

          <Card>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Type</TableHead>
                  <TableHead>Pattern</TableHead>
                  <TableHead>Enabled</TableHead>
                  <TableHead className="text-right">Remove</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(uaRulesQuery.data ?? []).length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={5} className="text-center text-xs text-muted-foreground py-8">
                      No custom suspicious User-Agent rules configured yet.
                    </TableCell>
                  </TableRow>
                ) : (
                  uaRulesQuery.data?.map((r) => (
                    <TableRow key={r.id}>
                      <TableCell className="font-medium">{r.name}</TableCell>
                      <TableCell className="font-mono text-xs">{r.match_type}</TableCell>
                      <TableCell className="font-mono text-xs">{r.pattern}</TableCell>
                      <TableCell>
                        <Switch checked={r.enabled} onCheckedChange={() => toggleUARuleMutation.mutate(r)} aria-label={`Toggle ${r.name}`} />
                      </TableCell>
                      <TableCell className="text-right">
                        <Button variant="ghost" size="icon-sm" onClick={() => deleteUARuleMutation.mutate(r.id)} aria-label={`Delete ${r.name}`}>
                          <Trash2 className="h-4 w-4 text-destructive" aria-hidden="true" />
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </Card>
        </TabsContent>

        <TabsContent value="events" className="space-y-4">
          <div className="flex items-center justify-between">
            <p className="text-xs text-muted-foreground">
              Privacy-safe classification records (daily salted IP hashes only; no raw visitor IP addresses stored).
            </p>
            <label className="flex items-center gap-2 text-xs text-foreground">
              <Switch checked={deniedOnly} onCheckedChange={setDeniedOnly} aria-label="Denied events only" />
              <span>Access-denied events only</span>
            </label>
          </div>
          <Card>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Time</TableHead>
                  <TableHead>Campaign / Path</TableHead>
                  <TableHead>Signals</TableHead>
                  <TableHead>Matched Rule &amp; Reason</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(eventsQuery.data ?? []).length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={4} className="text-center text-xs text-muted-foreground py-8">
                      No matching security events recorded yet.
                    </TableCell>
                  </TableRow>
                ) : (
                  eventsQuery.data?.map((ev) => (
                    <TableRow key={ev.id}>
                      <TableCell className="text-xs text-muted-foreground whitespace-nowrap">{formatDateTime(ev.occurred_at)}</TableCell>
                      <TableCell>
                        <div className="text-xs font-medium text-foreground">{ev.campaign_name || ev.campaign_public_id}</div>
                        <div className="font-mono text-[11px] text-muted-foreground">{ev.request_path || '/'}</div>
                      </TableCell>
                      <TableCell className="text-xs">
                        <div className="flex flex-wrap gap-1">
                          <span className="rounded bg-elevated px-1.5 py-0.5 uppercase font-mono text-[10px]">{ev.country || '—'}</span>
                          <span className="rounded bg-elevated px-1.5 py-0.5 text-[10px]">{ev.device}</span>
                          <span className="rounded bg-elevated px-1.5 py-0.5 uppercase font-mono text-[10px]">{ev.ip_version}</span>
                          {ev.is_bot && <span className="rounded bg-warning/15 text-warning px-1.5 py-0.5 text-[10px]">Bot</span>}
                          {ev.crawler_verified && (
                            <span className="rounded bg-success/15 text-success px-1.5 py-0.5 text-[10px] capitalize">
                              Verified {ev.crawler_provider || 'Crawler'}
                            </span>
                          )}
                          {ev.is_proxy && <span className="rounded bg-warning/15 text-warning px-1.5 py-0.5 text-[10px]">Proxy</span>}
                          {ev.is_empty_ua && <span className="rounded bg-destructive/15 text-destructive px-1.5 py-0.5 text-[10px]">Empty UA</span>}
                          {ev.is_suspicious_ua && <span className="rounded bg-destructive/15 text-destructive px-1.5 py-0.5 text-[10px]">Suspicious UA</span>}
                        </div>
                      </TableCell>
                      <TableCell className="text-xs">
                        <div className="flex items-center gap-1.5">
                          {ev.kind === 'blocked' && <ShieldAlert className="h-3.5 w-3.5 text-destructive shrink-0" aria-hidden="true" />}
                          <span className="font-medium text-foreground">{ev.matched_rule_name || ev.kind}</span>
                        </div>
                        {ev.denial_reason && <div className="text-[11px] text-muted-foreground">{ev.denial_reason}</div>}
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </Card>
        </TabsContent>
      </Tabs>

      <Dialog open={Boolean(editingRule)} onOpenChange={(open) => { if (!open) setEditingRule(null) }}>
        <DialogContent className="max-w-3xl">
          <DialogHeader>
            <DialogTitle>Edit Security Policy</DialogTitle>
            <DialogDescription>
              Modify rule conditions, logic operator, priority, enabled state, or denial message.
            </DialogDescription>
          </DialogHeader>
          {editingRule && (
            <SecurityRuleBuilder
              key={editingRule.id}
              initialRule={editingRule}
              onSubmit={(payload) => updateRuleMutation.mutate({ id: editingRule.id, payload })}
              onCancel={() => setEditingRule(null)}
              submitting={updateRuleMutation.isPending}
              submitLabel="Save Policy Changes"
            />
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}
