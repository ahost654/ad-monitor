import type { LucideIcon } from 'lucide-react'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'

interface StatCardProps {
  label: string
  value: string | number
  hint?: string
  icon?: LucideIcon
  loading?: boolean
}

export function StatCard({ label, value, hint, icon: Icon, loading }: StatCardProps) {
  return (
    <Card>
      <CardContent className="p-5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-[13px] font-medium text-muted-foreground">{label}</span>
          {Icon && <Icon className="h-4 w-4 text-muted-foreground shrink-0" aria-hidden="true" />}
        </div>
        {loading ? (
          <Skeleton className="mt-2.5 h-8 w-24" />
        ) : (
          <div className="mt-2 text-[28px] font-semibold leading-none tracking-tight text-foreground tabular-nums">
            {value}
          </div>
        )}
        {hint && (
          <div className="mt-2 text-xs text-muted-foreground truncate">{loading ? <Skeleton className="h-3.5 w-32" /> : hint}</div>
        )}
      </CardContent>
    </Card>
  )
}
