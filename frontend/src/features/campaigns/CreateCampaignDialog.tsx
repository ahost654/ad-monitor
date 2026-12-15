import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { toast } from 'sonner'
import { CheckCircle2 } from 'lucide-react'
import { Link } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input, Label } from '@/components/ui/input'
import { apiRequestRaw, ApiError } from '@/lib/api'
import type { Campaign } from '@/types/api'

const urlRule = z
  .string()
  .trim()
  .url('Enter a valid URL starting with https:// or http://')
  .refine((v) => /^https?:\/\//i.test(v), 'Only http and https URLs are allowed')

const schema = z.object({
  website_url: urlRule,
  destination_url: urlRule,
})

interface CreateCampaignDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated: (campaign: Campaign) => void
}

export function CreateCampaignDialog({ open, onOpenChange, onCreated }: CreateCampaignDialogProps) {
  const [createdCampaign, setCreatedCampaign] = useState<Campaign | null>(null)
  const [serverError, setServerError] = useState('')

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: { website_url: '', destination_url: '' },
  })

  const closeAndReset = (nextOpen: boolean) => {
    if (!nextOpen) {
      setCreatedCampaign(null)
      setServerError('')
      reset()
    }
    onOpenChange(nextOpen)
  }

  const onSubmit = async (values: z.infer<typeof schema>) => {
    setServerError('')
    try {
      const res = await apiRequestRaw<{ data: Campaign }>('/api/v1/campaigns', {
        method: 'POST',
        body: JSON.stringify(values),
      })
      setCreatedCampaign(res.data)
      onCreated(res.data)
      toast.success('Campaign created')
    } catch (err) {
      setServerError(err instanceof ApiError ? err.message : 'Unable to create campaign.')
    }
  }

  return (
    <Dialog open={open} onOpenChange={closeAndReset}>
      <DialogContent>
        {createdCampaign ? (
          <div className="space-y-4 py-2 text-center">
            <div className="mx-auto flex h-11 w-11 items-center justify-center rounded-full bg-success/10 text-success">
              <CheckCircle2 className="h-6 w-6" aria-hidden="true" />
            </div>
            <div className="space-y-1">
              <DialogTitle className="text-center">Campaign created</DialogTitle>
              <DialogDescription className="text-center">
                {createdCampaign.name} ({createdCampaign.public_id}) is active and ready for website installation.
              </DialogDescription>
            </div>
            <DialogFooter className="sm:justify-center pt-2">
              <Button type="button" variant="outline" onClick={() => closeAndReset(false)}>
                Close
              </Button>
              <Button asChild onClick={() => closeAndReset(false)}>
                <Link to={`/app/campaigns/${createdCampaign.id}`}>View installation instructions</Link>
              </Button>
            </DialogFooter>
          </div>
        ) : (
          <>
            <DialogHeader>
              <DialogTitle>Create Campaign</DialogTitle>
              <DialogDescription>Connect your website URL and destination URL.</DialogDescription>
            </DialogHeader>
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
              {serverError && (
                <div role="alert" className="rounded-md border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive">
                  {serverError}
                </div>
              )}

              <div className="space-y-1.5">
                <Label htmlFor="camp-website">Website URL</Label>
                <Input
                  id="camp-website"
                  type="url"
                  placeholder="https://yoursite.com/landing"
                  aria-invalid={Boolean(errors.website_url)}
                  {...register('website_url')}
                />
                {errors.website_url && <p className="text-xs text-destructive">{errors.website_url.message}</p>}
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="camp-destination">Destination URL</Label>
                <Input
                  id="camp-destination"
                  type="url"
                  placeholder="https://offer.example.com"
                  aria-invalid={Boolean(errors.destination_url)}
                  {...register('destination_url')}
                />
                {errors.destination_url && <p className="text-xs text-destructive">{errors.destination_url.message}</p>}
              </div>

              <DialogFooter>
                <Button type="button" variant="outline" onClick={() => closeAndReset(false)} disabled={isSubmitting}>
                  Cancel
                </Button>
                <Button type="submit" loading={isSubmitting}>
                  Create Campaign
                </Button>
              </DialogFooter>
            </form>
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}
