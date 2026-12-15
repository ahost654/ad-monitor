import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { AlertCircle, CheckCircle2, Loader2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { apiRequest, ApiError } from '@/lib/api'

const verificationCache = new Map<string, Promise<void>>()

function verifyTokenOnce(token: string): Promise<void> {
  const existing = verificationCache.get(token)
  if (existing) return existing
  const req = apiRequest('/api/v1/auth/verify-email', {
    method: 'POST',
    body: JSON.stringify({ token }),
  }).then(() => undefined)
  verificationCache.set(token, req)
  return req
}

export default function VerifyEmailPage() {
  const [params] = useSearchParams()
  const token = params.get('token') ?? ''
  const [state, setState] = useState<'loading' | 'success' | 'error'>(token ? 'loading' : 'error')
  const [message, setMessage] = useState(token ? '' : 'Missing verification token.')

  useEffect(() => {
    if (!token) return
    let active = true
    verifyTokenOnce(token)
      .then(() => {
        if (active) setState('success')
      })
      .catch((err) => {
        if (active) {
          setState('error')
          setMessage(err instanceof ApiError ? err.message : 'This verification link is invalid or expired.')
        }
      })
    return () => {
      active = false
    }
  }, [token])

  return (
    <Card>
      <CardContent className="pt-6 text-center space-y-4">
        {state === 'loading' && (
          <>
            <Loader2 className="mx-auto h-8 w-8 animate-spin text-primary" aria-hidden="true" />
            <p className="text-sm text-muted-foreground">Verifying your email address...</p>
          </>
        )}
        {state === 'success' && (
          <>
            <div className="mx-auto flex h-11 w-11 items-center justify-center rounded-full bg-success/10 text-success">
              <CheckCircle2 className="h-6 w-6" aria-hidden="true" />
            </div>
            <div className="space-y-1">
              <h1 className="text-lg font-semibold text-foreground">Email verified</h1>
              <p className="text-xs text-muted-foreground">Your account is active. You can now sign in.</p>
            </div>
            <Button asChild className="w-full">
              <Link to="/login">Sign in</Link>
            </Button>
          </>
        )}
        {state === 'error' && (
          <>
            <div className="mx-auto flex h-11 w-11 items-center justify-center rounded-full bg-destructive/10 text-destructive">
              <AlertCircle className="h-6 w-6" aria-hidden="true" />
            </div>
            <div className="space-y-1">
              <h1 className="text-lg font-semibold text-foreground">Verification failed</h1>
              <p className="text-xs text-muted-foreground">{message}</p>
            </div>
            <Button asChild variant="outline" className="w-full">
              <Link to="/login">Back to sign in</Link>
            </Button>
          </>
        )}
      </CardContent>
    </Card>
  )
}
