import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { toast } from 'sonner'
import { LifeBuoy, Mail, Megaphone, ShieldCheck } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input, Label, Textarea } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, ApiError } from '@/lib/api'
import { formatDate, formatDateTime } from '@/lib/format'
import { usePublicSettings } from '@/hooks/use-public-settings'
import type { Announcement, SupportTicket } from '@/types/api'

export default function SupportPage() {
  const queryClient = useQueryClient()
  const { data: settings } = usePublicSettings()
  const [subject, setSubject] = useState('')
  const [incidentId, setIncidentId] = useState('')
  const [message, setMessage] = useState('')

  const announcementsQuery = useQuery<Announcement[]>({
    queryKey: ['announcements'],
    queryFn: () => apiRequest<Announcement[]>('/api/v1/announcements'),
  })

  const ticketsQuery = useQuery<SupportTicket[]>({
    queryKey: ['support', 'tickets'],
    queryFn: () => apiRequest<SupportTicket[]>('/api/v1/support/tickets'),
  })

  const createTicketMutation = useMutation({
    mutationFn: () =>
      apiRequest<SupportTicket>('/api/v1/support/tickets', {
        method: 'POST',
        body: JSON.stringify({
          subject: subject.trim(),
          incident_id: incidentId.trim(),
          message: message.trim(),
        }),
      }),
    onSuccess: (ticket) => {
      setSubject('')
      setIncidentId('')
      setMessage('')
      queryClient.invalidateQueries({ queryKey: ['support', 'tickets'] })
      toast.success(`Support ticket ${ticket.reference_code} submitted`)
    },
    onError: (err) => toast.error(err instanceof ApiError ? err.message : 'Unable to submit ticket'),
  })

  return (
    <div className="space-y-6">
      <PageHeader
        title="Support"
        description="Submit false-positive appeals or billing questions, and review platform announcements."
        breadcrumbs={[{ label: 'Overview', to: '/app' }, { label: 'Support' }]}
      />

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Mail className="h-4 w-4 text-primary" aria-hidden="true" />
              Direct Support
            </CardTitle>
            <CardDescription>Reach the platform administrator for billing or account questions.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4 text-sm">
            <p className="text-text-secondary">
              Support email:{' '}
              <a
                href={`mailto:${settings?.support_email ?? 'support@example.com'}`}
                className="font-medium text-primary hover:underline"
              >
                {settings?.support_email ?? 'support@example.com'}
              </a>
            </p>
            <p className="text-xs text-muted-foreground">
              When contacting support about a USDT invoice, include the invoice ID and transaction hash from your Payments page.
            </p>
            <Button asChild variant="outline" size="sm">
              <Link to="/contact">Open public contact form</Link>
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <ShieldCheck className="h-4 w-4 text-success" aria-hidden="true" />
              Fail-Safe &amp; Transparent Access Control
            </CardTitle>
            <CardDescription>How your website behaves if a campaign pauses, expires, or denies a visitor.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2 text-[13px] text-text-secondary">
            <p>1. Your original website remains available if a campaign is paused, expires, or the API times out.</p>
            <p>2. Visitors blocked by an active security rule receive an explicit HTTP 403 notice with a false-positive appeal link.</p>
            <p>3. Routing never inspects or deceives advertising reviewers—all policies enforce uniform security rules.</p>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <LifeBuoy className="h-4 w-4 text-primary" aria-hidden="true" />
            Submit Support / False-Positive Ticket
          </CardTitle>
          <CardDescription>Report an access-control false positive (include an Incident ID if available) or account issue.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          <form
            onSubmit={(e) => {
              e.preventDefault()
              createTicketMutation.mutate()
            }}
            className="space-y-4"
          >
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="cust-ticket-sub">Subject</Label>
                <Input
                  id="cust-ticket-sub"
                  required
                  value={subject}
                  onChange={(e) => setSubject(e.target.value)}
                  placeholder="False-positive security rule review"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="cust-ticket-inc">Incident Reference ID (optional)</Label>
                <Input
                  id="cust-ticket-inc"
                  value={incidentId}
                  onChange={(e) => setIncidentId(e.target.value)}
                  placeholder="UUID from 403 access-denied notice"
                  className="font-mono text-xs"
                />
              </div>
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="cust-ticket-msg">Message</Label>
              <Textarea
                id="cust-ticket-msg"
                required
                rows={4}
                value={message}
                onChange={(e) => setMessage(e.target.value)}
                placeholder="Describe the blocked visitor request or support question..."
              />
            </div>
            <Button type="submit" loading={createTicketMutation.isPending}>
              Submit Ticket
            </Button>
          </form>

          {(ticketsQuery.data?.length ?? 0) > 0 && (
            <div className="border-t border-border pt-4 space-y-3">
              <h4 className="text-sm font-medium text-foreground">Your Recent Tickets</h4>
              <div className="space-y-2.5">
                {ticketsQuery.data?.map((t) => (
                  <div key={t.id} className="rounded-md border border-border bg-elevated/40 p-3 space-y-1 text-xs">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <span className="font-mono font-medium text-foreground">
                        {t.reference_code} · {t.subject}
                      </span>
                      <StatusBadge status={t.status} />
                    </div>
                    <p className="text-text-secondary">{t.message}</p>
                    {t.admin_notes && (
                      <p className="text-foreground pt-1">
                        <span className="font-medium">Admin Note:</span> {t.admin_notes}
                      </p>
                    )}
                    <p className="text-muted-foreground">{formatDateTime(t.created_at)}</p>
                  </div>
                ))}
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Megaphone className="h-4 w-4 text-muted-foreground" aria-hidden="true" />
            Announcements
          </CardTitle>
          <CardDescription>Recent service notices published by administrators.</CardDescription>
        </CardHeader>
        <CardContent>
          {announcementsQuery.isLoading ? (
            <div className="space-y-3">
              <Skeleton className="h-16 w-full" />
              <Skeleton className="h-16 w-full" />
            </div>
          ) : (announcementsQuery.data?.length ?? 0) === 0 ? (
            <p className="text-sm text-muted-foreground py-4">No announcements have been published.</p>
          ) : (
            <div className="space-y-3">
              {announcementsQuery.data?.map((item) => (
                <div key={item.id} className="rounded-md border border-border bg-elevated/40 p-4 space-y-1">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h4 className="text-sm font-medium text-foreground">{item.title}</h4>
                    <span className="text-xs text-muted-foreground">{formatDate(item.created_at)}</span>
                  </div>
                  <p className="text-[13px] text-text-secondary whitespace-pre-line">{item.body}</p>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
