import { useState } from 'react'
import { Plus, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input, Label } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import type { PolicyCondition, PolicyConditionGroup, SecurityRule } from '@/types/api'

const FIELD_OPTIONS = [
  { value: 'device', label: 'Device type' },
  { value: 'country', label: 'Country (GeoIP ISO-2)' },
  { value: 'ip_version', label: 'IP version (ipv4 / ipv6)' },
  { value: 'ip_cidr', label: 'IP or CIDR range' },
  { value: 'is_bot', label: 'Bot detected (true / false)' },
  { value: 'crawler_verified', label: 'Verified Google/Facebook crawler (true / false)' },
  { value: 'crawler_provider', label: 'Crawler provider (google / facebook)' },
  { value: 'is_proxy', label: 'Proxy detected (true / false)' },
  { value: 'is_empty_ua', label: 'Empty User-Agent (true / false)' },
  { value: 'is_suspicious_ua', label: 'Suspicious UA rule matched (true / false)' },
  { value: 'user_agent', label: 'User-Agent header' },
  { value: 'browser', label: 'Browser family' },
  { value: 'request_path', label: 'Protected request path' },
]

const OPERATOR_OPTIONS = [
  { value: 'eq', label: 'Equals' },
  { value: 'neq', label: 'Not equals' },
  { value: 'in', label: 'In list (comma-separated)' },
  { value: 'not_in', label: 'Not in list' },
  { value: 'contains', label: 'Contains' },
  { value: 'not_contains', label: 'Does not contain' },
  { value: 'prefix', label: 'Starts with (prefix)' },
  { value: 'regex', label: 'Matches regex' },
  { value: 'cidr_match', label: 'Matches IP / CIDR' },
  { value: 'not_cidr_match', label: 'Does not match IP / CIDR' },
]

export interface RuleFormPayload {
  name: string
  description: string
  action: 'allow' | 'deny'
  logic_operator: 'AND' | 'OR'
  priority: number
  enabled: boolean
  denial_reason: string
  conditions: PolicyConditionGroup
}

function toEditableConditions(rows?: PolicyCondition[]): PolicyCondition[] {
  if (!rows || rows.length === 0) {
    return [{ field: 'is_bot', operator: 'eq', value: 'true' }]
  }
  return rows.map((c) => ({
    field: c.field,
    operator: c.operator,
    value: (c.values && c.values.length > 0) ? c.values.join(', ') : (c.value ?? ''),
  }))
}

function defaultValueForField(field: string): { operator: string; value: string } {
  switch (field) {
    case 'is_bot':
    case 'crawler_verified':
    case 'is_proxy':
    case 'is_empty_ua':
    case 'is_suspicious_ua':
      return { operator: 'eq', value: 'true' }
    case 'crawler_provider':
      return { operator: 'eq', value: 'google' }
    case 'ip_cidr':
      return { operator: 'cidr_match', value: '203.0.113.0/24' }
    case 'request_path':
      return { operator: 'prefix', value: '/protected' }
    case 'country':
      return { operator: 'eq', value: 'US' }
    case 'ip_version':
      return { operator: 'eq', value: 'ipv4' }
    case 'device':
      return { operator: 'in', value: 'console,camera' }
    default:
      return { operator: 'contains', value: '' }
  }
}

export function SecurityRuleBuilder({
  initialRule,
  onSubmit,
  onCancel,
  submitting,
  submitLabel = 'Save Security Policy',
}: {
  initialRule?: SecurityRule
  onSubmit: (payload: RuleFormPayload) => void
  onCancel?: () => void
  submitting?: boolean
  submitLabel?: string
}) {
  const [name, setName] = useState(initialRule?.name ?? '')
  const [description, setDescription] = useState(initialRule?.description ?? '')
  const [action, setAction] = useState<'allow' | 'deny'>(initialRule?.action ?? 'deny')
  const [logic, setLogic] = useState<'AND' | 'OR'>(initialRule?.logic_operator ?? initialRule?.conditions?.operator ?? 'AND')
  const [priority, setPriority] = useState(initialRule?.priority ?? 100)
  const [enabled, setEnabled] = useState(initialRule?.enabled ?? true)
  const [denialReason, setDenialReason] = useState(initialRule?.denial_reason ?? '')
  const [conditions, setConditions] = useState<PolicyCondition[]>(() =>
    toEditableConditions(initialRule?.conditions?.conditions),
  )
  const firstNested = initialRule?.conditions?.groups?.[0]
  const [useNestedGroup, setUseNestedGroup] = useState(Boolean(firstNested))
  const [groupLogic, setGroupLogic] = useState<'AND' | 'OR'>(firstNested?.operator ?? 'OR')
  const [groupConditions, setGroupConditions] = useState<PolicyCondition[]>(() =>
    firstNested ? toEditableConditions(firstNested.conditions) : [{ field: 'is_proxy', operator: 'eq', value: 'true' }],
  )

  const updateRow = (idx: number, patch: Partial<PolicyCondition>, isGroup = false) => {
    const setter = isGroup ? setGroupConditions : setConditions
    const list = isGroup ? groupConditions : conditions
    setter(
      list.map((row, i) => {
        if (i !== idx) return row
        const next = { ...row, ...patch }
        if (patch.field && patch.field !== row.field) {
          const def = defaultValueForField(patch.field)
          next.operator = def.operator
          next.value = def.value
        }
        return next
      }),
    )
  }

  const handleCreate = (e: React.FormEvent) => {
    e.preventDefault()
    const normalize = (rows: PolicyCondition[]) =>
      rows.map((r) =>
        r.operator === 'in' || r.operator === 'not_in'
          ? {
              field: r.field,
              operator: r.operator,
              values: (r.value ?? '')
                .split(',')
                .map((s) => s.trim())
                .filter(Boolean),
            }
          : { field: r.field, operator: r.operator, value: r.value ?? '' },
      )

    const rootGroup: PolicyConditionGroup = {
      operator: logic,
      conditions: normalize(conditions),
      ...(useNestedGroup && groupConditions.length > 0
        ? {
            groups: [
              {
                operator: groupLogic,
                conditions: normalize(groupConditions),
              },
            ],
          }
        : {}),
    }

    onSubmit({
      name: name.trim(),
      description: description.trim(),
      action,
      logic_operator: logic,
      priority: Number(priority) || 100,
      enabled,
      denial_reason: denialReason.trim(),
      conditions: rootGroup,
    })
  }

  const renderRows = (rows: PolicyCondition[], isGroup: boolean) => (
    <div className="space-y-2">
      {rows.map((cond, idx) => (
        <div key={idx} className="grid gap-2 sm:grid-cols-[1fr_1fr_1fr_auto] items-center">
          <select
            aria-label="Condition field"
            value={cond.field}
            onChange={(e) => updateRow(idx, { field: e.target.value }, isGroup)}
            className="h-9 rounded-md border border-border bg-input px-2.5 text-xs text-foreground"
          >
            {FIELD_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
          <select
            aria-label="Condition operator"
            value={cond.operator}
            onChange={(e) => updateRow(idx, { operator: e.target.value }, isGroup)}
            className="h-9 rounded-md border border-border bg-input px-2.5 text-xs text-foreground"
          >
            {OPERATOR_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
          <Input
            aria-label="Condition value"
            value={cond.value ?? ''}
            onChange={(e) => updateRow(idx, { value: e.target.value }, isGroup)}
            placeholder="Value"
            className="h-9 text-xs"
          />
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            disabled={rows.length === 1 && !isGroup}
            onClick={() =>
              isGroup
                ? setGroupConditions((prev) => prev.filter((_, i) => i !== idx))
                : setConditions((prev) => prev.filter((_, i) => i !== idx))
            }
            aria-label="Remove condition"
          >
            <Trash2 className="h-3.5 w-3.5 text-muted-foreground" aria-hidden="true" />
          </Button>
        </div>
      ))}
    </div>
  )

  return (
    <form onSubmit={handleCreate} className="space-y-4">
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div className="space-y-1.5 sm:col-span-2">
          <Label htmlFor="rule-name">Rule Name</Label>
          <Input
            id="rule-name"
            required
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="e.g. Protect /members from bots and proxies"
          />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="rule-action">Action</Label>
          <select
            id="rule-action"
            value={action}
            onChange={(e) => setAction(e.target.value as 'allow' | 'deny')}
            className="h-10 w-full rounded-md border border-border bg-input px-3 text-sm text-foreground"
          >
            <option value="deny">Deny (403 Access Denied)</option>
            <option value="allow">Allow (Bypass lower rules)</option>
          </select>
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="rule-priority">Priority (lower runs first)</Label>
          <Input
            id="rule-priority"
            type="number"
            min={1}
            max={9999}
            value={priority}
            onChange={(e) => setPriority(Number(e.target.value))}
          />
        </div>
      </div>

      <div className="space-y-1.5">
        <Label htmlFor="rule-description">Description (optional)</Label>
        <Input
          id="rule-description"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Describe when and why this rule should be enabled"
        />
      </div>

      {action === 'deny' && (
        <div className="space-y-1.5">
          <Label htmlFor="rule-reason">Transparent Denial Reason (shown on 403 page &amp; logs)</Label>
          <Input
            id="rule-reason"
            value={denialReason}
            onChange={(e) => setDenialReason(e.target.value)}
            placeholder="e.g. Automated crawler or anonymous proxy detected on protected route"
          />
        </div>
      )}

      <div className="rounded-md border border-border bg-elevated/40 p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <span className="text-xs font-medium text-foreground">Match logic:</span>
            <select
              aria-label="Root logic operator"
              value={logic}
              onChange={(e) => setLogic(e.target.value as 'AND' | 'OR')}
              className="h-8 rounded-md border border-border bg-input px-2 text-xs text-foreground"
            >
              <option value="AND">ALL conditions (AND)</option>
              <option value="OR">ANY condition (OR)</option>
            </select>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => setConditions((prev) => [...prev, { field: 'device', operator: 'eq', value: 'unknown' }])}
          >
            <Plus className="h-3.5 w-3.5" aria-hidden="true" />
            Add condition
          </Button>
        </div>

        {renderRows(conditions, false)}

        <div className="border-t border-border pt-3 space-y-3">
          <div className="flex items-center justify-between">
            <span className="text-xs text-muted-foreground">Include nested condition group (for combined AND/OR expressions)</span>
            <Switch checked={useNestedGroup} onCheckedChange={setUseNestedGroup} aria-label="Toggle nested condition group" />
          </div>
          {useNestedGroup && (
            <div className="rounded-md border border-dashed border-border p-3 space-y-2.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <select
                  aria-label="Nested group logic operator"
                  value={groupLogic}
                  onChange={(e) => setGroupLogic(e.target.value as 'AND' | 'OR')}
                  className="h-8 rounded-md border border-border bg-input px-2 text-xs text-foreground"
                >
                  <option value="OR">Nested group: ANY (OR)</option>
                  <option value="AND">Nested group: ALL (AND)</option>
                </select>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => setGroupConditions((prev) => [...prev, { field: 'is_empty_ua', operator: 'eq', value: 'true' }])}
                >
                  <Plus className="h-3.5 w-3.5" aria-hidden="true" />
                  Add group condition
                </Button>
              </div>
              {renderRows(groupConditions, true)}
            </div>
          )}
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <label className="flex items-center gap-2 text-xs text-foreground">
          <Switch checked={enabled} onCheckedChange={setEnabled} aria-label="Enable rule" />
          <span>Rule enabled</span>
        </label>
        <div className="flex items-center gap-2">
          {onCancel && (
            <Button type="button" variant="outline" onClick={onCancel} disabled={submitting}>
              Cancel
            </Button>
          )}
          <Button type="submit" loading={submitting} disabled={!name.trim()}>
            {submitLabel}
          </Button>
        </div>
      </div>
    </form>
  )
}
