const SCALE = 1_000_000

export function formatUSDT(micro: number): string {
  const negative = micro < 0
  const abs = Math.abs(Math.trunc(micro))
  const whole = Math.floor(abs / SCALE)
  const frac = abs % SCALE
  const fracStr = String(frac).padStart(6, '0')
  let trimmed = fracStr.replace(/0+$/, '')
  if (trimmed.length < 2) {
    trimmed = fracStr.slice(0, 2)
  }
  return `${negative ? '-' : ''}${whole.toLocaleString('en-US')}.${trimmed}`
}

export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat('en-US', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date)
}

export function formatDate(iso: string | null | undefined): string {
  if (!iso) return '—'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat('en-US', {
    dateStyle: 'medium',
  }).format(date)
}

export function formatRemaining(expiresAt: string | null | undefined, nowMs = Date.now()): string {
  if (!expiresAt) return '—'
  const target = new Date(expiresAt).getTime()
  if (Number.isNaN(target)) return '—'
  const diff = target - nowMs
  if (diff <= 0) return 'Expired'
  const totalMinutes = Math.floor(diff / 60_000)
  const days = Math.floor(totalMinutes / (60 * 24))
  const hours = Math.floor((totalMinutes % (60 * 24)) / 60)
  const minutes = totalMinutes % 60
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${minutes}m`
  return `${minutes}m`
}

export function formatCountdown(expiresAt: string | null | undefined, nowMs = Date.now()): string {
  if (!expiresAt) return '00:00'
  const target = new Date(expiresAt).getTime()
  if (Number.isNaN(target)) return '00:00'
  const diffSec = Math.max(0, Math.floor((target - nowMs) / 1000))
  const hours = Math.floor(diffSec / 3600)
  const mins = Math.floor((diffSec % 3600) / 60)
  const secs = diffSec % 60
  if (hours > 0) {
    return `${String(hours).padStart(2, '0')}:${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
  }
  return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
}

export function formatLimit(limit: number | null | undefined): string {
  if (limit === null || limit === undefined) return 'Unlimited'
  return `${limit} ${limit === 1 ? 'campaign' : 'campaigns'}`
}

export function tronExplorerTxUrl(txId: string): string | null {
  if (!txId || txId.startsWith('sim_')) return null
  return `https://tronscan.org/#/transaction/${encodeURIComponent(txId)}`
}
