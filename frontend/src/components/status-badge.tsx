import {
  AlertTriangle,
  Ban,
  CheckCircle2,
  Clock,
  PauseCircle,
  RefreshCw,
  ShieldAlert,
  XCircle,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'

type StatusVariant = 'success' | 'warning' | 'destructive' | 'info' | 'secondary' | 'default'

const STATUS_MAP: Record<string, { label: string; variant: StatusVariant; icon: typeof CheckCircle2 }> = {
  active: { label: 'Active', variant: 'success', icon: CheckCircle2 },
  confirmed: { label: 'Confirmed', variant: 'success', icon: CheckCircle2 },
  overpaid: { label: 'Overpaid', variant: 'success', icon: CheckCircle2 },
  paused: { label: 'Paused', variant: 'warning', icon: PauseCircle },
  pending: { label: 'Pending', variant: 'secondary', icon: Clock },
  detected: { label: 'Detected', variant: 'info', icon: RefreshCw },
  confirming: { label: 'Confirming', variant: 'info', icon: RefreshCw },
  underpaid: { label: 'Underpaid', variant: 'warning', icon: AlertTriangle },
  manual_review: { label: 'Manual review', variant: 'warning', icon: ShieldAlert },
  expired: { label: 'Expired', variant: 'secondary', icon: Clock },
  suspended: { label: 'Suspended', variant: 'destructive', icon: Ban },
  failed: { label: 'Failed', variant: 'destructive', icon: XCircle },
  cancelled: { label: 'Cancelled', variant: 'secondary', icon: XCircle },
  deleted: { label: 'Deleted', variant: 'destructive', icon: XCircle },
  available: { label: 'Available', variant: 'success', icon: CheckCircle2 },
  assigned: { label: 'Assigned', variant: 'info', icon: Clock },
  retired: { label: 'Retired', variant: 'secondary', icon: Ban },
  allow: { label: 'Allow', variant: 'success', icon: CheckCircle2 },
  deny: { label: 'Deny', variant: 'destructive', icon: Ban },
  open: { label: 'Open', variant: 'warning', icon: AlertTriangle },
  investigating: { label: 'Investigating', variant: 'info', icon: RefreshCw },
  resolved: { label: 'Resolved', variant: 'success', icon: CheckCircle2 },
  dismissed: { label: 'Dismissed', variant: 'secondary', icon: XCircle },
}

export function StatusBadge({ status, label }: { status: string; label?: string }) {
  const entry = STATUS_MAP[status] ?? {
    label: status.replace(/_/g, ' '),
    variant: 'secondary' as StatusVariant,
    icon: Clock,
  }
  const Icon = entry.icon
  return (
    <Badge variant={entry.variant}>
      <Icon className="h-3 w-3" aria-hidden="true" />
      <span>{label ?? entry.label}</span>
    </Badge>
  )
}
