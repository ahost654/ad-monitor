import { useState } from 'react'
import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom'
import * as DialogPrimitive from '@radix-ui/react-dialog'
import {
  Activity,
  ChevronLeft,
  ChevronRight,
  CreditCard,
  FileText,
  Globe,
  HelpCircle,
  LayoutDashboard,
  LifeBuoy,
  LogOut,
  Megaphone,
  Menu,
  PanelLeft,
  Receipt,
  Settings,
  Shield,
  ShieldCheck,
  Sliders,
  Users,
  Wallet,
  X,
  type LucideIcon,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { ThemeToggle } from '@/components/theme-toggle'
import { useAuth } from '@/hooks/use-auth'
import { usePublicSettings } from '@/hooks/use-public-settings'
import { cn } from '@/lib/utils'

interface NavItem {
  label: string
  to: string
  icon: LucideIcon
  end?: boolean
}

const CUSTOMER_NAV: NavItem[] = [
  { label: 'Overview', to: '/app', icon: LayoutDashboard, end: true },
  { label: 'Campaigns', to: '/app/campaigns', icon: Globe },
  { label: 'Subscription', to: '/app/subscription', icon: CreditCard },
  { label: 'Payments', to: '/app/payments', icon: Receipt },
  { label: 'Settings', to: '/app/settings', icon: Settings },
  { label: 'Support', to: '/app/support', icon: HelpCircle },
]

const ADMIN_NAV: NavItem[] = [
  { label: 'Overview', to: '/admin', icon: LayoutDashboard, end: true },
  { label: 'Users', to: '/admin/users', icon: Users },
  { label: 'Campaigns', to: '/admin/campaigns', icon: Globe },
  { label: 'Subscription Plans', to: '/admin/plans', icon: CreditCard },
  { label: 'Payments', to: '/admin/payments', icon: Receipt },
  { label: 'Wallets', to: '/admin/wallets', icon: Wallet },
  { label: 'Security & Bots', to: '/admin/security', icon: ShieldCheck },
  { label: 'Support Tickets', to: '/admin/tickets', icon: LifeBuoy },
  { label: 'Global Settings', to: '/admin/settings', icon: Sliders },
  { label: 'System Logs', to: '/admin/logs', icon: FileText },
  { label: 'Announcements', to: '/admin/announcements', icon: Megaphone },
]

function BrandMark({ appName, collapsed }: { appName: string; collapsed?: boolean }) {
  return (
    <div className="flex items-center gap-2.5 min-w-0">
      <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-primary text-primary-foreground">
        <Activity className="h-4 w-4" aria-hidden="true" />
      </div>
      {!collapsed && (
        <span className="truncate text-sm font-semibold tracking-tight text-foreground">{appName}</span>
      )}
    </div>
  )
}

export function AppShell({ mode }: { mode: 'customer' | 'admin' }) {
  const { user, logout } = useAuth()
  const { data: settings } = usePublicSettings()
  const navigate = useNavigate()
  const [collapsed, setCollapsed] = useState(false)
  const [mobileOpen, setMobileOpen] = useState(false)

  const appName = settings?.app_name || 'Ad Traffic Monitor'
  const navItems = mode === 'admin' ? ADMIN_NAV : CUSTOMER_NAV
  const initials = (user?.display_name || user?.email || 'U').slice(0, 2).toUpperCase()

  const handleLogout = async () => {
    navigate('/login', { replace: true })
    await logout()
  }

  const renderLinks = (isCollapsed: boolean, onSelect?: () => void) => (
    <nav aria-label={mode === 'admin' ? 'Administrator navigation' : 'Customer navigation'} className="flex-1 space-y-1 px-2.5 py-3">
      {navItems.map((item) => {
        const Icon = item.icon
        return (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.end}
            onClick={onSelect}
            title={isCollapsed ? item.label : undefined}
            className={({ isActive }) =>
              cn(
                'flex items-center gap-3 rounded-md px-3 py-2 text-[13px] font-medium transition-colors duration-150 min-h-10',
                isCollapsed && 'justify-center px-0',
                isActive
                  ? 'bg-primary-muted text-primary'
                  : 'text-text-secondary hover:bg-elevated hover:text-foreground',
              )
            }
          >
            <Icon className="h-[18px] w-[18px] shrink-0" aria-hidden="true" />
            {!isCollapsed && <span className="truncate">{item.label}</span>}
          </NavLink>
        )
      })}
    </nav>
  )

  return (
    <div className="min-h-screen bg-background text-foreground flex">
      {/* Desktop Collapsible Sidebar */}
      <aside
        className={cn(
          'hidden lg:flex lg:flex-col lg:shrink-0 border-r border-border bg-card transition-[width] duration-200 sticky top-0 h-screen',
          collapsed ? 'w-16' : 'w-60',
        )}
      >
        <div className={cn('flex h-14 items-center border-b border-border px-3', collapsed ? 'justify-center' : 'justify-between')}>
          <Link to={mode === 'admin' ? '/admin' : '/app'} className="min-w-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-md">
            <BrandMark appName={appName} collapsed={collapsed} />
          </Link>
          {!collapsed && (
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              onClick={() => setCollapsed(true)}
              aria-label="Collapse sidebar"
            >
              <ChevronLeft className="h-4 w-4" aria-hidden="true" />
            </Button>
          )}
        </div>

        {renderLinks(collapsed)}

        <div className="border-t border-border p-2.5 space-y-1">
          {collapsed && (
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              className="w-full"
              onClick={() => setCollapsed(false)}
              aria-label="Expand sidebar"
            >
              <ChevronRight className="h-4 w-4" aria-hidden="true" />
            </Button>
          )}
          {user?.role === 'administrator' && (
            <Link
              to={mode === 'admin' ? '/app' : '/admin'}
              className={cn(
                'flex items-center gap-2.5 rounded-md px-3 py-2 text-[13px] font-medium text-text-secondary hover:bg-elevated hover:text-foreground transition-colors min-h-9',
                collapsed && 'justify-center px-0',
              )}
              title={mode === 'admin' ? 'Customer Dashboard' : 'Admin Console'}
            >
              {mode === 'admin' ? (
                <PanelLeft className="h-4 w-4 shrink-0" aria-hidden="true" />
              ) : (
                <Shield className="h-4 w-4 shrink-0" aria-hidden="true" />
              )}
              {!collapsed && <span>{mode === 'admin' ? 'Customer View' : 'Admin Console'}</span>}
            </Link>
          )}
        </div>
      </aside>

      {/* Mobile Navigation Drawer */}
      <DialogPrimitive.Root open={mobileOpen} onOpenChange={setMobileOpen}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-black/60 lg:hidden" />
          <DialogPrimitive.Content
            className="fixed inset-y-0 left-0 z-50 flex w-72 max-w-[85vw] flex-col border-r border-border bg-card shadow-xl lg:hidden focus:outline-none"
            aria-label="Navigation menu"
          >
            <DialogPrimitive.Title className="sr-only">Navigation menu</DialogPrimitive.Title>
            <div className="flex h-14 items-center justify-between border-b border-border px-4">
              <BrandMark appName={appName} />
              <DialogPrimitive.Close asChild>
                <Button type="button" variant="ghost" size="icon-sm" aria-label="Close navigation menu">
                  <X className="h-4 w-4" aria-hidden="true" />
                </Button>
              </DialogPrimitive.Close>
            </div>
            <div className="flex-1 overflow-y-auto">{renderLinks(false, () => setMobileOpen(false))}</div>
            {user?.role === 'administrator' && (
              <div className="border-t border-border p-3">
                <Link
                  to={mode === 'admin' ? '/app' : '/admin'}
                  onClick={() => setMobileOpen(false)}
                  className="flex items-center gap-2.5 rounded-md px-3 py-2 text-sm font-medium text-text-secondary hover:bg-elevated hover:text-foreground"
                >
                  <Shield className="h-4 w-4" aria-hidden="true" />
                  <span>{mode === 'admin' ? 'Switch to Customer View' : 'Switch to Admin Console'}</span>
                </Link>
              </div>
            )}
          </DialogPrimitive.Content>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>

      {/* Main Content Area */}
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex h-14 items-center justify-between gap-3 border-b border-border bg-card px-4 sm:px-6 lg:px-8">
          <div className="flex items-center gap-3 min-w-0">
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              className="lg:hidden"
              onClick={() => setMobileOpen(true)}
              aria-label="Open navigation menu"
            >
              <Menu className="h-5 w-5" aria-hidden="true" />
            </Button>
            <span className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              {mode === 'admin' ? 'Administrator Console' : 'Workspace'}
            </span>
            {settings?.payment_provider === 'simulated' && (
              <span className="hidden sm:inline-flex items-center rounded-sm border border-warning/30 bg-warning/10 px-2 py-0.5 text-[11px] font-medium text-warning">
                Simulated Payments
              </span>
            )}
          </div>

          <div className="flex items-center gap-2">
            <ThemeToggle />
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="sm" className="gap-2 pl-2 pr-2.5">
                  <span className="flex h-6 w-6 items-center justify-center rounded-full bg-primary-muted text-[11px] font-semibold text-primary">
                    {initials}
                  </span>
                  <span className="hidden sm:inline max-w-[160px] truncate text-xs text-foreground">
                    {user?.display_name || user?.email}
                  </span>
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-56">
                <DropdownMenuLabel className="space-y-0.5">
                  <div className="truncate text-xs font-medium text-foreground">{user?.display_name || 'Account'}</div>
                  <div className="truncate text-[11px] font-normal text-muted-foreground">{user?.email}</div>
                </DropdownMenuLabel>
                <DropdownMenuSeparator />
                {user?.role === 'administrator' && (
                  <DropdownMenuItem onSelect={() => navigate(mode === 'admin' ? '/app' : '/admin')}>
                    <Shield aria-hidden="true" />
                    <span>{mode === 'admin' ? 'Customer Dashboard' : 'Admin Console'}</span>
                  </DropdownMenuItem>
                )}
                <DropdownMenuItem onSelect={() => navigate('/app/settings')}>
                  <Settings aria-hidden="true" />
                  <span>Account Settings</span>
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem onSelect={handleLogout} className="text-destructive focus:text-destructive">
                  <LogOut aria-hidden="true" />
                  <span>Sign out</span>
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </header>

        {settings?.maintenance_mode && (
          <div className="border-b border-warning/30 bg-warning/10 px-4 py-2 text-xs text-warning sm:px-6 lg:px-8">
            Maintenance mode is currently enabled. Customer API access is temporarily restricted.
          </div>
        )}

        <main className="flex-1 px-4 py-6 sm:px-6 lg:px-8 lg:py-8">
          <div className="mx-auto w-full max-w-[1280px]">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  )
}
