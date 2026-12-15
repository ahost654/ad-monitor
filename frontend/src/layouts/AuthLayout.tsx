import { Link, Outlet } from 'react-router-dom'
import { Activity } from 'lucide-react'
import { ThemeToggle } from '@/components/theme-toggle'
import { usePublicSettings } from '@/hooks/use-public-settings'

export function AuthLayout() {
  const { data: settings } = usePublicSettings()
  const appName = settings?.app_name || 'Ad Traffic Monitor'

  return (
    <div className="min-h-screen flex flex-col bg-background text-foreground">
      <header className="flex h-16 items-center justify-between px-4 sm:px-6">
        <Link to="/" className="flex items-center gap-2.5 text-sm font-semibold tracking-tight text-foreground">
          <div className="flex h-8 w-8 items-center justify-center rounded-md bg-primary text-primary-foreground">
            <Activity className="h-4 w-4" aria-hidden="true" />
          </div>
          <span>{appName}</span>
        </Link>
        <ThemeToggle />
      </header>
      <main className="flex flex-1 items-center justify-center px-4 py-8">
        <div className="w-full max-w-[420px]">
          <Outlet />
        </div>
      </main>
    </div>
  )
}
