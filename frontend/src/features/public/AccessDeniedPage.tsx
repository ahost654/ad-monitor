import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { toast } from 'sonner'
import { CheckCircle2, LifeBuoy, ShieldAlert } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input, Label, Textarea } from '@/components/ui/input'
import { StatusBadge } from '@/components/status-badge'
import { apiRequest, ApiError } from '@/lib/api'
import type { SupportTicket } from '@/types/api'

const ticketSchema = z.object({
  name: z.string().trim().max(100).optional(),
  email: z.string().email('Enter a valid email address'),
  subject: z.string().trim().min(3, 'Enter a short subject').max(160),
  message: z.string().trim().min(10, 'Describe why this access restriction appears to be a false positive').max(4000),
})

export default function AccessDeniedPage() {
  const [params] = useSearchParams()
  const ref = params.get('ref') ?? ''
  const campaign = params.get('campaign') ?? ''
  const reason = params.get('reason') ?? ''
  const rule = params.get('rule') ?? ''
  const reqPath = params.get('path') ?? ''

  const [createdTicket, setCreatedTicket] = useState<SupportTicket | null>(null)

  const form = useForm<z.infer<typeof ticketSchema>>({
    resolver: zodResolver(ticketSchema),
    defaultValues: {
      name: '',
      email: '',
      subject: rule ? `False positive review: ${rule}` : 'False-positive access restriction appeal',
      message: '',
    },
  })

  const onSubmit = async (values: z.infer<typeof ticketSchema>) => {
    try {
      const ticket = await apiRequest<SupportTicket>('/api/v1/support/tickets', {
        method: 'POST',
        body: JSON.stringify({
          email: values.email,
          name: values.name ?? '',
          subject: values.subject,
          message: values.message,
          incident_id: ref,
          campaign_public_id: campaign,
          request_path: reqPath,
          denial_reason: reason,
          matched_rule_name: rule,
        }),
      })
      setCreatedTicket(ticket)
      form.reset()
      toast.success(`Support ticket ${ticket.reference_code} submitted`)
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Unable to submit support ticket.')
    }
  }

  return (
    <section className="py-12 sm:py-16">
      <div className="mx-auto max-w-2xl px-4 sm:px-6 space-y-6">
        <Card className="border-destructive/30">
          <CardHeader className="space-y-3">
            <div className="flex items-center justify-between gap-2">
              <StatusBadge status="deny" label="403 · Access Denied" />
              {ref && (
                <span className="font-mono text-xs text-muted-foreground">
                  Ref: {ref.slice(0, 18)}
                </span>
              )}
            </div>
            <CardTitle className="flex items-center gap-2 text-2xl">
              <ShieldAlert className="h-5 w-5 text-destructive shrink-0" aria-hidden="true" />
              Access to this resource was restricted
            </CardTitle>
            <CardDescription>
              This website enforces automated security and bot-protection policies. No content is hidden or substituted selectively—restricted requests receive this explicit notice and an appeal option.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-2 text-xs text-text-secondary">
            {reason && (
              <p>
                <span className="font-medium text-foreground">Denial Reason:</span> {reason}
              </p>
            )}
            {rule && (
              <p>
                <span className="font-medium text-foreground">Matched Security Rule:</span> {rule}
              </p>
            )}
            {reqPath && (
              <p>
                <span className="font-medium text-foreground">Requested Path:</span>{' '}
                <code className="font-mono">{reqPath}</code>
              </p>
            )}
            {campaign && (
              <p>
                <span className="font-medium text-foreground">Campaign ID:</span>{' '}
                <code className="font-mono">{campaign}</code>
              </p>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <LifeBuoy className="h-4 w-4 text-primary" aria-hidden="true" />
              Report a False Positive
            </CardTitle>
            <CardDescription>
              If you are a legitimate visitor blocked in error, submit this support ticket with your reference details for administrator review.
            </CardDescription>
          </CardHeader>
          <CardContent>
            {createdTicket ? (
              <div className="space-y-4 py-4 text-center">
                <div className="mx-auto flex h-11 w-11 items-center justify-center rounded-full bg-success/10 text-success">
                  <CheckCircle2 className="h-6 w-6" aria-hidden="true" />
                </div>
                <div className="space-y-1">
                  <p className="text-sm font-medium text-foreground">
                    Support ticket <span className="font-mono">{createdTicket.reference_code}</span> has been recorded.
                  </p>
                  <p className="text-xs text-muted-foreground">
                    An administrator will review the matched policy rule and respond to {createdTicket.requester_email}.
                  </p>
                </div>
                <div className="flex justify-center gap-2 pt-1">
                  <Button type="button" variant="outline" size="sm" onClick={() => setCreatedTicket(null)}>
                    Submit another ticket
                  </Button>
                  <Button asChild variant="ghost" size="sm">
                    <Link to="/">Return home</Link>
                  </Button>
                </div>
              </div>
            ) : (
              <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4" noValidate>
                <div className="grid gap-4 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label htmlFor="fp-email">Email</Label>
                    <Input id="fp-email" type="email" placeholder="you@example.com" {...form.register('email')} />
                    {form.formState.errors.email && (
                      <p className="text-xs text-destructive">{form.formState.errors.email.message}</p>
                    )}
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="fp-name">Name (optional)</Label>
                    <Input id="fp-name" placeholder="Your name" {...form.register('name')} />
                  </div>
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="fp-subject">Subject</Label>
                  <Input id="fp-subject" {...form.register('subject')} />
                  {form.formState.errors.subject && (
                    <p className="text-xs text-destructive">{form.formState.errors.subject.message}</p>
                  )}
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="fp-message">Details</Label>
                  <Textarea
                    id="fp-message"
                    rows={4}
                    placeholder="Explain what page you tried to reach and what network/browser you were using."
                    {...form.register('message')}
                  />
                  {form.formState.errors.message && (
                    <p className="text-xs text-destructive">{form.formState.errors.message.message}</p>
                  )}
                </div>
                <Button type="submit" loading={form.formState.isSubmitting}>
                  Submit False-Positive Ticket
                </Button>
              </form>
            )}
          </CardContent>
        </Card>
      </div>
    </section>
  )
}
