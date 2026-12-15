import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Megaphone, Pencil, Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input, Label, Textarea } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, ApiError } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import type { Announcement } from '@/types/api'

interface Draft {
  id?: string
  title: string
  body: string
  audience: 'all' | 'customers' | 'administrators'
  published: boolean
}

const EMPTY: Draft = { title: '', body: '', audience: 'customers', published: true }

export default function AdminAnnouncementsPage() {
  const queryClient = useQueryClient()
  const [draft, setDraft] = useState<Draft | null>(null)

  const listQuery = useQuery<Announcement[]>({
    queryKey: ['admin', 'announcements'],
    queryFn: () => apiRequest<Announcement[]>('/api/v1/admin/announcements'),
  })

  const saveMutation = useMutation({
    mutationFn: (item: Draft) => {
      const payload = {
        title: item.title,
        body: item.body,
        audience: item.audience,
        published: item.published,
      }
      if (item.id) {
        return apiRequest(`/api/v1/admin/announcements/${item.id}`, {
          method: 'PATCH',
          body: JSON.stringify(payload),
        })
      }
      return apiRequest('/api/v1/admin/announcements', {
        method: 'POST',
        body: JSON.stringify(payload),
      })
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'announcements'] })
      queryClient.invalidateQueries({ queryKey: ['announcements'] })
      setDraft(null)
      toast.success('Announcement saved')
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to save announcement'),
  })

  return (
    <div className="space-y-6">
      <PageHeader
        title="Announcements"
        description="Publish service updates and maintenance notices to customers or administrators."
        breadcrumbs={[{ label: 'Admin', to: '/admin' }, { label: 'Announcements' }]}
        actions={
          <Button onClick={() => setDraft(EMPTY)}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            New announcement
          </Button>
        }
      />

      {listQuery.isLoading ? (
        <Skeleton className="h-48 w-full" />
      ) : listQuery.isError ? (
        <ErrorState message={listQuery.error.message} onRetry={() => listQuery.refetch()} />
      ) : (listQuery.data?.length ?? 0) === 0 ? (
        <EmptyState
          icon={Megaphone}
          title="No announcements"
          description="Create an announcement to notify customers on their dashboard."
          action={<Button onClick={() => setDraft(EMPTY)}>Create announcement</Button>}
        />
      ) : (
        <div className="space-y-3">
          {listQuery.data?.map((item) => (
            <Card key={item.id}>
              <CardContent className="flex flex-col gap-3 p-5 sm:flex-row sm:items-start sm:justify-between">
                <div className="space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 className="font-medium text-foreground">{item.title}</h3>
                    <StatusBadge status={item.published ? 'active' : 'paused'} label={item.published ? 'Published' : 'Draft'} />
                    <span className="rounded bg-elevated px-2 py-0.5 text-xs capitalize text-muted-foreground">
                      {item.audience}
                    </span>
                  </div>
                  <p className="text-[13px] text-text-secondary whitespace-pre-line">{item.body}</p>
                  <p className="text-xs text-muted-foreground">{formatDateTime(item.created_at)}</p>
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() =>
                    setDraft({
                      id: item.id,
                      title: item.title,
                      body: item.body,
                      audience: item.audience,
                      published: item.published,
                    })
                  }
                >
                  <Pencil className="h-3.5 w-3.5" aria-hidden="true" />
                  Edit
                </Button>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      <Dialog open={Boolean(draft)} onOpenChange={(open) => { if (!open) setDraft(null) }}>
        <DialogContent>
          {draft && (
            <>
              <DialogHeader>
                <DialogTitle>{draft.id ? 'Edit Announcement' : 'New Announcement'}</DialogTitle>
              </DialogHeader>
              <div className="space-y-4">
                <div className="space-y-1.5">
                  <Label htmlFor="ann-title">Title</Label>
                  <Input
                    id="ann-title"
                    value={draft.title}
                    onChange={(e) => setDraft({ ...draft, title: e.target.value })}
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="ann-body">Message</Label>
                  <Textarea
                    id="ann-body"
                    value={draft.body}
                    onChange={(e) => setDraft({ ...draft, body: e.target.value })}
                  />
                </div>
                <div className="grid gap-3 sm:grid-cols-2 items-end">
                  <div className="space-y-1.5">
                    <Label>Audience</Label>
                    <Select
                      value={draft.audience}
                      onValueChange={(v) => setDraft({ ...draft, audience: v as Draft['audience'] })}
                    >
                      <SelectTrigger><SelectValue /></SelectTrigger>
                      <SelectContent>
                        <SelectItem value="all">All users</SelectItem>
                        <SelectItem value="customers">Customers</SelectItem>
                        <SelectItem value="administrators">Administrators</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <div className="flex items-center gap-2 pb-2">
                    <Switch
                      checked={draft.published}
                      onCheckedChange={(checked) => setDraft({ ...draft, published: checked })}
                      id="ann-pub"
                    />
                    <Label htmlFor="ann-pub">Published</Label>
                  </div>
                </div>
              </div>
              <DialogFooter>
                <Button variant="outline" onClick={() => setDraft(null)}>Cancel</Button>
                <Button loading={saveMutation.isPending} onClick={() => saveMutation.mutate(draft)}>
                  Save announcement
                </Button>
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}
