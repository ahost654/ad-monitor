import { useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { toast } from 'sonner'
import { ShieldCheck } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input, Label } from '@/components/ui/input'
import { apiRequest, ApiError } from '@/lib/api'
import { useAuth } from '@/hooks/use-auth'
import type { User } from '@/types/api'

const schema = z.object({
  email: z.string().email('Enter a valid email address'),
  password: z.string().min(1, 'Enter your password'),
  code: z.string().optional(),
})

type FormValues = z.infer<typeof schema>

export default function LoginPage() {
  const { setUser } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [needsTotp, setNeedsTotp] = useState(false)
  const [unverifiedEmail, setUnverifiedEmail] = useState('')
  const [resending, setResending] = useState(false)
  const [serverError, setServerError] = useState('')

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { email: '', password: '', code: '' },
  })

  const from = (location.state as { from?: string } | null)?.from

  const onSubmit = async (values: FormValues) => {
    setServerError('')
    setUnverifiedEmail('')
    try {
      const user = await apiRequest<User>('/api/v1/auth/login', {
        method: 'POST',
        body: JSON.stringify(values),
      })
      setUser(user)
      toast.success('Signed in')
      if (from && (user.role === 'administrator' ? from.startsWith('/admin') : from.startsWith('/app'))) {
        navigate(from, { replace: true })
      } else {
        navigate(user.role === 'administrator' ? '/admin' : '/app', { replace: true })
      }
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.code === 'totp_required') {
          setNeedsTotp(true)
          setServerError('Enter the 6-digit authenticator code or a recovery code.')
          return
        }
        if (err.code === 'email_unverified') {
          setUnverifiedEmail(values.email)
        }
        setServerError(err.message)
      } else {
        setServerError('Unable to sign in right now. Try again.')
      }
    }
  }

  const handleResend = async () => {
    if (!unverifiedEmail) return
    setResending(true)
    try {
      await apiRequest('/api/v1/auth/resend-verification', {
        method: 'POST',
        body: JSON.stringify({ email: unverifiedEmail }),
      })
      toast.success('Verification link sent if the account is pending')
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Unable to send verification link')
    } finally {
      setResending(false)
    }
  }

  return (
    <Card>
      <CardHeader className="space-y-1.5">
        <CardTitle className="text-xl font-semibold">Sign in</CardTitle>
        <CardDescription>Access your campaigns, traffic analytics, and billing.</CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
          {serverError && (
            <div role="alert" className="rounded-md border border-destructive/30 bg-destructive/10 px-3 py-2.5 text-xs text-destructive space-y-2">
              <p>{serverError}</p>
              {unverifiedEmail && (
                <Button type="button" variant="outline" size="sm" loading={resending} onClick={handleResend}>
                  Resend verification email
                </Button>
              )}
            </div>
          )}

          <div className="space-y-1.5">
            <Label htmlFor="login-email">Email</Label>
            <Input
              id="login-email"
              type="email"
              autoComplete="email"
              placeholder="you@company.com"
              aria-invalid={Boolean(errors.email)}
              {...register('email')}
            />
            {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
          </div>

          <div className="space-y-1.5">
            <div className="flex items-center justify-between">
              <Label htmlFor="login-password">Password</Label>
              <Link to="/forgot-password" className="text-xs text-primary hover:underline">
                Forgot password?
              </Link>
            </div>
            <Input
              id="login-password"
              type="password"
              autoComplete="current-password"
              placeholder="Enter your password"
              aria-invalid={Boolean(errors.password)}
              {...register('password')}
            />
            {errors.password && <p className="text-xs text-destructive">{errors.password.message}</p>}
          </div>

          {needsTotp ? (
            <div className="space-y-1.5">
              <Label htmlFor="login-totp" className="inline-flex items-center gap-1.5">
                <ShieldCheck className="h-3.5 w-3.5 text-primary" aria-hidden="true" />
                Authenticator or recovery code
              </Label>
              <Input
                id="login-totp"
                type="text"
                autoComplete="one-time-code"
                placeholder="123456"
                autoFocus
                {...register('code')}
              />
            </div>
          ) : (
            <button
              type="button"
              onClick={() => setNeedsTotp(true)}
              className="text-xs text-muted-foreground hover:text-foreground transition-colors"
            >
              Have two-factor authentication enabled? Enter code
            </button>
          )}

          <Button type="submit" className="w-full" loading={isSubmitting}>
            Sign in
          </Button>
        </form>

        <p className="mt-5 text-center text-xs text-muted-foreground">
          Need an account?{' '}
          <Link to="/register" className="font-medium text-primary hover:underline">
            Create one
          </Link>
        </p>
      </CardContent>
    </Card>
  )
}
