import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { Mail, Megaphone, ShieldCheck } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { PageHeader } from '@/components/page-header'
import { apiRequest } from '@/lib/api'
import { formatDate } from '@/lib/format'
import { usePublicSettings } from '@/hooks/use-public-settings'
import type { Announcement } from '@/types/api'

export default function SupportPage() {
  const { data: settings } = usePublicSettings()
  const announcementsQuery = useQuery<Announcement[]>({
    queryKey: ['announcements'],
    queryFn: () => apiRequest<Announcement[]>('/api/v1/announcements'),
  })

  return (
    <div className="space-y-6">
      <PageHeader
        title="Support"
        description="Integration guidance, billing help, and platform announcements."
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
              <Link to="/contact">Open contact form</Link>
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <ShieldCheck className="h-4 w-4 text-success" aria-hidden="true" />
              Fail-Safe Integration Guarantees
            </CardTitle>
            <CardDescription>How your website behaves if a campaign pauses or expires.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2 text-[13px] text-text-secondary">
            <p>1. Your original website remains available if a campaign is paused or your subscription expires.</p>
            <p>2. The PHP integration uses a short request timeout and falls back cleanly if the API is unreachable.</p>
            <p>3. Every eligible visitor is routed uniformly to your configured destination URL.</p>
          </CardContent>
        </Card>
      </div>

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
