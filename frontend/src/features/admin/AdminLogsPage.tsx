import { useQuery } from '@tanstack/react-query'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import type { AuditLogEntry, SystemHealth } from '@/types/api'

export default function AdminLogsPage() {
  const healthQuery = useQuery<SystemHealth>({
    queryKey: ['admin', 'health'],
    queryFn: () => apiRequest<SystemHealth>('/api/v1/admin/health'),
  })

  const auditQuery = useQuery<AuditLogEntry[]>({
    queryKey: ['admin', 'audit'],
    queryFn: () => apiRequest<AuditLogEntry[]>('/api/v1/admin/audit?limit=50'),
  })

  return (
    <div className="space-y-6">
      <PageHeader
        title="System Logs & Jobs"
        description="Background job status, worker errors, security events, and administrative audit trail."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'System Logs' }]}
      />

      <Card>
        <CardHeader>
          <CardTitle>Background Worker Jobs</CardTitle>
          <CardDescription>
            Last heartbeat: {healthQuery.data?.worker_heartbeat ? healthQuery.data.worker_heartbeat.replace(/"/g, '') : 'Not recorded'}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {healthQuery.isLoading ? (
            <Skeleton className="h-40 w-full" />
          ) : healthQuery.isError ? (
            <ErrorState message={healthQuery.error.message} onRetry={() => healthQuery.refetch()} />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Job</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Last Success</TableHead>
                  <TableHead>Last Error</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(healthQuery.data?.jobs ?? []).length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={4} className="text-center text-xs text-muted-foreground py-6">
                      Start the worker process to populate job execution records.
                    </TableCell>
                  </TableRow>
                ) : (
                  healthQuery.data?.jobs.map((job) => (
                    <TableRow key={job.name}>
                      <TableCell className="font-mono text-xs text-foreground">{job.name}</TableCell>
                      <TableCell>
                        <StatusBadge status={job.last_error ? 'failed' : 'active'} label={job.last_error ? 'Error' : 'Healthy'} />
                      </TableCell>
                      <TableCell className="text-xs text-muted-foreground">{formatDateTime(job.last_success_at)}</TableCell>
                      <TableCell className="max-w-xs truncate font-mono text-xs text-destructive">
                        {job.last_error || '—'}
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Audit & Security Events</CardTitle>
          <CardDescription>Recent authentication, billing, and administrative events.</CardDescription>
        </CardHeader>
        <CardContent>
          {auditQuery.isLoading ? (
            <Skeleton className="h-48 w-full" />
          ) : auditQuery.isError ? (
            <ErrorState message={auditQuery.error.message} onRetry={() => auditQuery.refetch()} />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Action</TableHead>
                  <TableHead>Target</TableHead>
                  <TableHead>Metadata</TableHead>
                  <TableHead>Timestamp</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(auditQuery.data ?? []).map((entry) => (
                  <TableRow key={entry.id}>
                    <TableCell className="font-mono text-xs font-medium text-foreground">{entry.action}</TableCell>
                    <TableCell className="text-xs text-text-secondary">
                      {entry.target_type} {entry.target_id ? `· ${entry.target_id.slice(0, 12)}` : ''}
                    </TableCell>
                    <TableCell className="max-w-xs truncate font-mono text-[11px] text-muted-foreground">
                      {JSON.stringify(entry.metadata)}
                    </TableCell>
                    <TableCell className="text-xs text-muted-foreground whitespace-nowrap">
                      {formatDateTime(entry.created_at)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
