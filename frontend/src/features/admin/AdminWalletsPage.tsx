import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Plus, ShieldCheck, Wallet } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label, Textarea } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, ApiError } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import type { WalletsResponse } from '@/types/api'

export default function AdminWalletsPage() {
  const queryClient = useQueryClient()
  const [rawAddresses, setRawAddresses] = useState('')

  const walletsQuery = useQuery<WalletsResponse>({
    queryKey: ['admin', 'wallets'],
    queryFn: () => apiRequest<WalletsResponse>('/api/v1/admin/wallets'),
  })

  const importMutation = useMutation({
    mutationFn: (addresses: string[]) =>
      apiRequest<{ inserted: number }>('/api/v1/admin/wallets/addresses', {
        method: 'POST',
        body: JSON.stringify({ addresses }),
      }),
    onSuccess: (res) => {
      setRawAddresses('')
      queryClient.invalidateQueries({ queryKey: ['admin', 'wallets'] })
      toast.success(`Imported ${res.inserted} watch-only address${res.inserted === 1 ? '' : 'es'}`)
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to import addresses'),
  })

  const handleImport = () => {
    const lines = rawAddresses
      .split(/\r?\n/)
      .map((s) => s.trim())
      .filter(Boolean)
    if (lines.length === 0) {
      toast.error('Enter at least one public TRON address starting with T')
      return
    }
    importMutation.mutate(lines)
  }

  const data = walletsQuery.data

  return (
    <div className="space-y-6">
      <PageHeader
        title="Wallets"
        description="Manage watch-only deposit address allocation. Private keys are never stored or accepted by the API."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'Wallets' }]}
      />

      <Card className="border-info/30 bg-info/5">
        <CardContent className="flex flex-col gap-3 p-4 text-xs sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-start gap-3">
            <ShieldCheck className="mt-0.5 h-4 w-4 shrink-0 text-info" aria-hidden="true" />
            <div className="space-y-1">
              <p className="font-medium text-foreground">
                Wallet provider: <span className="uppercase">{data?.provider ?? 'mock'}</span> · Automatic fund sweep:{' '}
                <strong>{data?.sweep_enabled ? 'Enabled' : 'Disabled'}</strong>
              </p>
              <p className="text-text-secondary">
                Import public watch-only TRON addresses (Base58Check validated, starting with T). Never paste private keys or seed phrases.
              </p>
            </div>
          </div>
          {data?.counts && (
            <div className="flex shrink-0 items-center gap-3 font-medium tabular-nums">
              <span className="rounded border border-border bg-card px-2.5 py-1 text-success">
                {data.counts.available} available
              </span>
              <span className="rounded border border-border bg-card px-2.5 py-1 text-info">
                {data.counts.assigned} assigned
              </span>
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Import Watch-Only TRON Addresses</CardTitle>
          <CardDescription>Paste one public TRC20 address per line. Duplicate or malformed entries are ignored.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="space-y-1.5">
            <Label htmlFor="wallet-import">Public Deposit Addresses</Label>
            <Textarea
              id="wallet-import"
              value={rawAddresses}
              onChange={(e) => setRawAddresses(e.target.value)}
              placeholder="T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb"
              className="font-mono text-xs"
            />
          </div>
          <Button type="button" loading={importMutation.isPending} onClick={handleImport}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            Import addresses
          </Button>
        </CardContent>
      </Card>

      {walletsQuery.isLoading ? (
        <Card><CardContent className="p-6"><Skeleton className="h-32 w-full" /></CardContent></Card>
      ) : walletsQuery.isError ? (
        <ErrorState message={walletsQuery.error.message} onRetry={() => walletsQuery.refetch()} />
      ) : (data?.addresses?.length ?? 0) === 0 ? (
        <EmptyState
          icon={Wallet}
          title="No deposit addresses recorded"
          description="In development mock mode, deterministic addresses are allocated automatically on checkout."
        />
      ) : (
        <Card>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Address</TableHead>
                <TableHead>Index</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.addresses.map((w) => (
                <TableRow key={w.address}>
                  <TableCell className="font-mono text-xs text-foreground">{w.address}</TableCell>
                  <TableCell className="tabular-nums text-muted-foreground">{w.derivation_index}</TableCell>
                  <TableCell><StatusBadge status={w.status} /></TableCell>
                  <TableCell className="text-xs text-muted-foreground">{formatDateTime(w.created_at)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Card>
      )}
    </div>
  )
}
