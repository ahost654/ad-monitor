import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { toast } from 'sonner'
import { CheckCircle2, Mail } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input, Label, Textarea } from '@/components/ui/input'
import { apiRequest, ApiError } from '@/lib/api'
import { usePublicSettings } from '@/hooks/use-public-settings'

const schema = z.object({
  name: z.string().trim().min(1, 'Enter your name').max(100),
  email: z.string().email('Enter a valid email address'),
  subject: z.string().trim().min(1, 'Enter a subject').max(150),
  message: z.string().trim().min(10, 'Please include at least 10 characters').max(4000),
})

export default function ContactPage() {
  const { data: settings } = usePublicSettings()
  const [sent, setSent] = useState(false)

  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: { name: '', email: '', subject: '', message: '' },
  })

  const onSubmit = async (values: z.infer<typeof schema>) => {
    try {
      await apiRequest('/api/v1/contact', {
        method: 'POST',
        body: JSON.stringify(values),
      })
      setSent(true)
      form.reset()
      toast.success('Message sent')
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Unable to send message right now.')
    }
  }

  return (
    <section className="py-14 sm:py-20">
      <div className="mx-auto max-w-3xl px-4 sm:px-6 space-y-8">
        <div className="space-y-2">
          <h1 className="text-3xl font-semibold tracking-tight text-foreground">Contact</h1>
          <p className="text-sm text-text-secondary">
            Questions about plans, USDT billing, or technical setup? Send a message or email{' '}
            <a href={`mailto:${settings?.support_email ?? 'support@example.com'}`} className="text-primary hover:underline">
              {settings?.support_email ?? 'support@example.com'}
            </a>.
          </p>
        </div>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Mail className="h-4 w-4 text-primary" aria-hidden="true" />
              Send a message
            </CardTitle>
            <CardDescription>Our support team will respond to your email address.</CardDescription>
          </CardHeader>
          <CardContent>
            {sent ? (
              <div className="py-6 text-center space-y-3">
                <div className="mx-auto flex h-11 w-11 items-center justify-center rounded-full bg-success/10 text-success">
                  <CheckCircle2 className="h-6 w-6" aria-hidden="true" />
                </div>
                <p className="text-sm font-medium text-foreground">Your message has been queued for delivery.</p>
                <Button type="button" variant="outline" size="sm" onClick={() => setSent(false)}>
                  Send another message
                </Button>
              </div>
            ) : (
              <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4" noValidate>
                <div className="grid gap-4 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label htmlFor="contact-name">Name</Label>
                    <Input id="contact-name" {...form.register('name')} />
                    {form.formState.errors.name && (
                      <p className="text-xs text-destructive">{form.formState.errors.name.message}</p>
                    )}
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="contact-email">Email</Label>
                    <Input id="contact-email" type="email" {...form.register('email')} />
                    {form.formState.errors.email && (
                      <p className="text-xs text-destructive">{form.formState.errors.email.message}</p>
                    )}
                  </div>
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="contact-subject">Subject</Label>
                  <Input id="contact-subject" {...form.register('subject')} />
                  {form.formState.errors.subject && (
                    <p className="text-xs text-destructive">{form.formState.errors.subject.message}</p>
                  )}
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="contact-msg">Message</Label>
                  <Textarea id="contact-msg" rows={5} {...form.register('message')} />
                  {form.formState.errors.message && (
                    <p className="text-xs text-destructive">{form.formState.errors.message.message}</p>
                  )}
                </div>
                <Button type="submit" loading={form.formState.isSubmitting}>
                  Send message
                </Button>
              </form>
            )}
          </CardContent>
        </Card>
      </div>
    </section>
  )
}
