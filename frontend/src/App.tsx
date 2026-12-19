import { Suspense, lazy, type ReactNode } from 'react'
import { BrowserRouter, Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Toaster } from 'sonner'
import { ThemeProvider } from '@/components/theme-provider'
import { TooltipProvider } from '@/components/ui/tooltip'
import { Skeleton } from '@/components/ui/skeleton'
import { AuthProvider } from '@/hooks/auth-provider'
import { useAuth } from '@/hooks/use-auth'
import { AppShell } from '@/layouts/AppShell'
import { AuthLayout } from '@/layouts/AuthLayout'
import { PublicLayout } from '@/layouts/PublicLayout'

const LandingPage = lazy(() => import('@/features/public/LandingPage'))
const PricingPage = lazy(() => import('@/features/public/PricingPage'))
const ContactPage = lazy(() => import('@/features/public/ContactPage'))
const AccessDeniedPage = lazy(() => import('@/features/public/AccessDeniedPage'))
const LegalPage = lazy(() => import('@/features/public/LegalPage'))

const LoginPage = lazy(() => import('@/features/auth/LoginPage'))
const RegisterPage = lazy(() => import('@/features/auth/RegisterPage'))
const VerifyEmailPage = lazy(() => import('@/features/auth/VerifyEmailPage'))
const ForgotPasswordPage = lazy(() => import('@/features/auth/ForgotPasswordPage'))
const ResetPasswordPage = lazy(() => import('@/features/auth/ResetPasswordPage'))

const OverviewPage = lazy(() => import('@/features/dashboard/OverviewPage'))
const CampaignsPage = lazy(() => import('@/features/campaigns/CampaignsPage'))
const CampaignDetailPage = lazy(() => import('@/features/campaigns/CampaignDetailPage'))
const SubscriptionPage = lazy(() => import('@/features/subscriptions/SubscriptionPage'))
const PaymentsPage = lazy(() => import('@/features/payments/PaymentsPage'))
const CheckoutPage = lazy(() => import('@/features/payments/CheckoutPage'))
const SettingsPage = lazy(() => import('@/features/account/SettingsPage'))
const SupportPage = lazy(() => import('@/features/account/SupportPage'))

const AdminOverviewPage = lazy(() => import('@/features/admin/AdminOverviewPage'))
const AdminUsersPage = lazy(() => import('@/features/admin/AdminUsersPage'))
const AdminCampaignsPage = lazy(() => import('@/features/admin/AdminCampaignsPage'))
const AdminPlansPage = lazy(() => import('@/features/admin/AdminPlansPage'))
const AdminPaymentsPage = lazy(() => import('@/features/admin/AdminPaymentsPage'))
const AdminWalletsPage = lazy(() => import('@/features/admin/AdminWalletsPage'))
const AdminSettingsPage = lazy(() => import('@/features/admin/AdminSettingsPage'))
const AdminSecurityPage = lazy(() => import('@/features/admin/AdminSecurityPage'))
const AdminTicketsPage = lazy(() => import('@/features/admin/AdminTicketsPage'))
const AdminLogsPage = lazy(() => import('@/features/admin/AdminLogsPage'))
const AdminAnnouncementsPage = lazy(() => import('@/features/admin/AdminAnnouncementsPage'))

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
})

function PageFallback() {
  return (
    <div className="space-y-4 p-6">
      <Skeleton className="h-8 w-56" />
      <Skeleton className="h-44 w-full" />
    </div>
  )
}

function RequireAuth({ children }: { children: ReactNode }) {
  const { user, isLoading, isSigningOut } = useAuth()
  const location = useLocation()
  if (isLoading) return <PageFallback />
  if (!user) return <Navigate to="/login" state={isSigningOut ? undefined : { from: location.pathname }} replace />
  return <>{children}</>
}

function RequireAdmin({ children }: { children: ReactNode }) {
  const { user, isLoading, isSigningOut } = useAuth()
  const location = useLocation()
  if (isLoading) return <PageFallback />
  if (!user) return <Navigate to="/login" state={isSigningOut ? undefined : { from: location.pathname }} replace />
  if (user.role !== 'administrator') return <Navigate to="/app" replace />
  return <>{children}</>
}

export function AppRoutes() {
  return (
    <Suspense fallback={<PageFallback />}>
      <Routes>
        <Route element={<PublicLayout />}>
          <Route path="/" element={<LandingPage />} />
          <Route path="/pricing" element={<PricingPage />} />
          <Route path="/contact" element={<ContactPage />} />
          <Route path="/access-denied" element={<AccessDeniedPage />} />
          <Route path="/terms" element={<LegalPage kind="terms" />} />
          <Route path="/privacy" element={<LegalPage kind="privacy" />} />
          <Route path="/acceptable-use" element={<LegalPage kind="acceptable-use" />} />
          <Route path="/refund-policy" element={<LegalPage kind="refund" />} />
        </Route>

        <Route element={<AuthLayout />}>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/verify-email" element={<VerifyEmailPage />} />
          <Route path="/forgot-password" element={<ForgotPasswordPage />} />
          <Route path="/reset-password" element={<ResetPasswordPage />} />
        </Route>

        <Route
          path="/app"
          element={
            <RequireAuth>
              <AppShell mode="customer" />
            </RequireAuth>
          }
        >
          <Route index element={<OverviewPage />} />
          <Route path="campaigns" element={<CampaignsPage />} />
          <Route path="campaigns/:id" element={<CampaignDetailPage />} />
          <Route path="subscription" element={<SubscriptionPage />} />
          <Route path="payments" element={<PaymentsPage />} />
          <Route path="payments/:id" element={<CheckoutPage />} />
          <Route path="settings" element={<SettingsPage />} />
          <Route path="support" element={<SupportPage />} />
        </Route>

        <Route
          path="/admin"
          element={
            <RequireAdmin>
              <AppShell mode="admin" />
            </RequireAdmin>
          }
        >
          <Route index element={<AdminOverviewPage />} />
          <Route path="users" element={<AdminUsersPage />} />
          <Route path="campaigns" element={<AdminCampaignsPage />} />
          <Route path="plans" element={<AdminPlansPage />} />
          <Route path="payments" element={<AdminPaymentsPage />} />
          <Route path="wallets" element={<AdminWalletsPage />} />
          <Route path="security" element={<AdminSecurityPage />} />
          <Route path="tickets" element={<AdminTicketsPage />} />
          <Route path="settings" element={<AdminSettingsPage />} />
          <Route path="logs" element={<AdminLogsPage />} />
          <Route path="announcements" element={<AdminAnnouncementsPage />} />
        </Route>

        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </Suspense>
  )
}

export default function App() {
  return (
    <ThemeProvider>
      <QueryClientProvider client={queryClient}>
        <TooltipProvider>
          <AuthProvider>
            <BrowserRouter>
              <AppRoutes />
            </BrowserRouter>
            <Toaster richColors position="bottom-right" />
          </AuthProvider>
        </TooltipProvider>
      </QueryClientProvider>
    </ThemeProvider>
  )
}
