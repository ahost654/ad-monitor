import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { toast } from 'sonner'
import { Copy, KeyRound, ShieldCheck, ShieldOff } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input, Label } from '@/components/ui/input'
import { PageHeader } from '@/components/page-header'
import { StatusBadge } from '@/components/status-badge'
import { QrCodeSvg } from '@/components/qr-code'
import { apiRequest, ApiError } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import { useAuth } from '@/hooks/use-auth'

const passwordSchema = z
  .object({
    current_password: z.string().min(1, 'Enter your current password'),
    new_password: z
      .string()
      .min(12, 'Use at least 12 characters')
      .max(128, 'Maximum 128 characters')
      .refine((v) => /[a-zA-Z]/.test(v) && /\d/.test(v), 'Include at least one letter and one number'),
    confirm_password: z.string(),
  })
  .refine((v) => v.new_password === v.confirm_password, {
    message: 'New passwords do not match',
    path: ['confirm_password'],
  })

export default function SettingsPage() {
  const { user, refetch } = useAuth()
  const [totpSetup, setTotpSetup] = useState<{ secret: string; otpauth_url: string } | null>(null)
  const [totpCode, setTotpCode] = useState('')
  const [recoveryCodes, setRecoveryCodes] = useState<string[] | null>(null)
  const [totpBusy, setTotpBusy] = useState(false)
  const [disablePassword, setDisablePassword] = useState('')
  const [disableCode, setDisableCode] = useState('')

  const pwForm = useForm<z.infer<typeof passwordSchema>>({
    resolver: zodResolver(passwordSchema),
    defaultValues: { current_password: '', new_password: '', confirm_password: '' },
  })

  const onChangePassword = async (values: z.infer<typeof passwordSchema>) => {
    try {
      await apiRequest('/api/v1/auth/change-password', {
        method: 'POST',
        body: JSON.stringify({
          current_password: values.current_password,
          new_password: values.new_password,
        }),
      })
      pwForm.reset()
      toast.success('Password updated')
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Unable to update password')
    }
  }

  const startTotp = async () => {
    setTotpBusy(true)
    try {
      const data = await apiRequest<{ secret: string; otpauth_url: string }>('/api/v1/auth/totp/setup', {
        method: 'POST',
      })
      setTotpSetup(data)
      setRecoveryCodes(null)
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Unable to start two-factor setup')
    } finally {
      setTotpBusy(false)
    }
  }

  const confirmTotp = async () => {
    if (!totpCode.trim()) return
    setTotpBusy(true)
    try {
      const res = await apiRequest<{ recovery_codes: string[] }>('/api/v1/auth/totp/confirm', {
        method: 'POST',
        body: JSON.stringify({ code: totpCode.trim() }),
      })
      setRecoveryCodes(res.recovery_codes)
      setTotpSetup(null)
      setTotpCode('')
      await refetch()
      toast.success('Two-factor authentication enabled')
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Invalid authentication code')
    } finally {
      setTotpBusy(false)
    }
  }

  const disableTotp = async () => {
    if (!disablePassword || !disableCode) {
      toast.error('Enter your password and current authenticator code')
      return
    }
    setTotpBusy(true)
    try {
      await apiRequest('/api/v1/auth/totp/disable', {
        method: 'POST',
        body: JSON.stringify({ password: disablePassword, code: disableCode.trim() }),
      })
      setDisablePassword('')
      setDisableCode('')
      setRecoveryCodes(null)
      await refetch()
      toast.success('Two-factor authentication disabled')
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Unable to disable two-factor authentication')
    } finally {
      setTotpBusy(false)
    }
  }

  const copyText = async (value: string, label: string) => {
    await navigator.clipboard.writeText(value)
    toast.success(`${label} copied`)
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Account Settings"
        description="Manage your account details, password, and two-factor authentication."
        breadcrumbs={[{ label: 'Overview', to: '/app' }, { label: 'Settings' }]}
      />

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Profile</CardTitle>
            <CardDescription>Account identity and verification status.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4 text-sm">
            <div className="flex items-center justify-between border-b border-border pb-3">
              <span className="text-muted-foreground">Name</span>
              <span className="font-medium text-foreground">{user?.display_name || '—'}</span>
            </div>
            <div className="flex items-center justify-between border-b border-border pb-3">
              <span className="text-muted-foreground">Email</span>
              <span className="font-medium text-foreground">{user?.email}</span>
            </div>
            <div className="flex items-center justify-between border-b border-border pb-3">
              <span className="text-muted-foreground">Role</span>
              <span className="capitalize font-medium text-foreground">{user?.role}</span>
            </div>
            <div className="flex items-center justify-between border-b border-border pb-3">
              <span className="text-muted-foreground">Status</span>
              <StatusBadge status={user?.status ?? 'pending'} />
            </div>
            <div className="flex items-center justify-between">
              <span className="text-muted-foreground">Member since</span>
              <span className="text-foreground">{formatDateTime(user?.created_at)}</span>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <KeyRound className="h-4 w-4 text-muted-foreground" aria-hidden="true" />
              Change Password
            </CardTitle>
            <CardDescription>Use at least 12 characters with letters and numbers.</CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={pwForm.handleSubmit(onChangePassword)} className="space-y-4">
              <div className="space-y-1.5">
                <Label htmlFor="pw-current">Current password</Label>
                <Input id="pw-current" type="password" autoComplete="current-password" {...pwForm.register('current_password')} />
                {pwForm.formState.errors.current_password && (
                  <p className="text-xs text-destructive">{pwForm.formState.errors.current_password.message}</p>
                )}
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="pw-next">New password</Label>
                <Input id="pw-next" type="password" autoComplete="new-password" {...pwForm.register('new_password')} />
                {pwForm.formState.errors.new_password && (
                  <p className="text-xs text-destructive">{pwForm.formState.errors.new_password.message}</p>
                )}
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="pw-confirm">Confirm new password</Label>
                <Input id="pw-confirm" type="password" autoComplete="new-password" {...pwForm.register('confirm_password')} />
                {pwForm.formState.errors.confirm_password && (
                  <p className="text-xs text-destructive">{pwForm.formState.errors.confirm_password.message}</p>
                )}
              </div>
              <Button type="submit" loading={pwForm.formState.isSubmitting}>
                Update password
              </Button>
            </form>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <CardTitle className="flex items-center gap-2">
                <ShieldCheck className="h-4 w-4 text-primary" aria-hidden="true" />
                Two-Factor Authentication (TOTP)
              </CardTitle>
              <CardDescription>
                Protect your account with an authenticator app. Administrators must enable TOTP in production.
              </CardDescription>
            </div>
            <StatusBadge status={user?.totp_enabled ? 'active' : 'paused'} label={user?.totp_enabled ? 'Enabled' : 'Disabled'} />
          </div>
        </CardHeader>
        <CardContent className="space-y-5">
          {recoveryCodes && (
            <div className="rounded-md border border-warning/30 bg-warning/10 p-4 space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-sm font-medium text-warning">Save your recovery codes</p>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => copyText(recoveryCodes.join('\n'), 'Recovery codes')}
                >
                  <Copy className="h-3.5 w-3.5" aria-hidden="true" />
                  Copy all
                </Button>
              </div>
              <p className="text-xs text-muted-foreground">
                Each recovery code works once if you lose access to your authenticator app. Store them safely now.
              </p>
              <div className="grid grid-cols-2 gap-2 sm:grid-cols-4 font-mono text-xs">
                {recoveryCodes.map((code) => (
                  <div key={code} className="rounded border border-border bg-card px-2.5 py-1.5 text-center text-foreground">
                    {code}
                  </div>
                ))}
              </div>
            </div>
          )}

          {!user?.totp_enabled && !totpSetup && (
            <Button type="button" onClick={startTotp} loading={totpBusy}>
              Enable two-factor authentication
            </Button>
          )}

          {totpSetup && (
            <div className="grid gap-6 md:grid-cols-[auto_1fr] items-start">
              <QrCodeSvg value={totpSetup.otpauth_url} size={176} />
              <div className="space-y-4">
                <div className="space-y-1">
                  <p className="text-sm font-medium text-foreground">Scan with your authenticator app</p>
                  <p className="text-xs text-muted-foreground">
                    If you cannot scan the QR code, enter this setup key manually:
                  </p>
                  <div className="flex flex-wrap items-center gap-2 pt-1">
                    <code className="rounded border border-border bg-elevated px-2.5 py-1 font-mono text-xs text-foreground">
                      {totpSetup.secret}
                    </code>
                    <Button type="button" variant="outline" size="sm" onClick={() => copyText(totpSetup.secret, 'Setup key')}>
                      <Copy className="h-3.5 w-3.5" aria-hidden="true" />
                      Copy
                    </Button>
                  </div>
                </div>
                <div className="flex flex-wrap items-end gap-3">
                  <div className="space-y-1.5">
                    <Label htmlFor="totp-confirm-code">Verification code</Label>
                    <Input
                      id="totp-confirm-code"
                      value={totpCode}
                      onChange={(e) => setTotpCode(e.target.value)}
                      placeholder="123456"
                      className="w-40 font-mono"
                    />
                  </div>
                  <Button type="button" onClick={confirmTotp} loading={totpBusy}>
                    Verify & enable
                  </Button>
                  <Button type="button" variant="ghost" onClick={() => setTotpSetup(null)} disabled={totpBusy}>
                    Cancel
                  </Button>
                </div>
              </div>
            </div>
          )}

          {user?.totp_enabled && (
            <div className="rounded-md border border-border bg-elevated/40 p-4 space-y-3">
              <div className="flex items-center gap-2 text-sm font-medium text-foreground">
                <ShieldOff className="h-4 w-4 text-muted-foreground" aria-hidden="true" />
                Disable two-factor authentication
              </div>
              <div className="grid gap-3 sm:grid-cols-3 items-end">
                <div className="space-y-1.5">
                  <Label htmlFor="disable-pw">Current password</Label>
                  <Input
                    id="disable-pw"
                    type="password"
                    value={disablePassword}
                    onChange={(e) => setDisablePassword(e.target.value)}
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="disable-code">Authenticator code</Label>
                  <Input
                    id="disable-code"
                    value={disableCode}
                    onChange={(e) => setDisableCode(e.target.value)}
                    placeholder="123456"
                    className="font-mono"
                  />
                </div>
                <Button type="button" variant="destructive" onClick={disableTotp} loading={totpBusy}>
                  Disable 2FA
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
