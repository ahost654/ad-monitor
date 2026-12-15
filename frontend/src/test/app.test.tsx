import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import type { ReactNode } from 'react'
import { StatusBadge } from '@/components/status-badge'
import { CreateCampaignDialog } from '@/features/campaigns/CreateCampaignDialog'
import LegalPage from '@/features/public/LegalPage'
import LandingPage from '@/features/public/LandingPage'
import { formatCountdown, formatLimit, formatUSDT, tronExplorerTxUrl } from '@/lib/format'

function renderWithProviders(ui: ReactNode) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>{ui}</MemoryRouter>
    </QueryClientProvider>,
  )
}

describe('formatting utilities', () => {
  it('formats micro-USDT without floating point rounding noise', () => {
    expect(formatUSDT(0)).toBe('0.00')
    expect(formatUSDT(2_000_000)).toBe('2.00')
    expect(formatUSDT(12_345_678)).toBe('12.345678')
    expect(formatUSDT(100_500_000)).toBe('100.50')
  })

  it('formats campaign limits including unlimited null', () => {
    expect(formatLimit(null)).toBe('Unlimited')
    expect(formatLimit(1)).toBe('1 campaign')
    expect(formatLimit(10)).toBe('10 campaigns')
  })

  it('formats countdowns and explorer links safely', () => {
    const base = Date.UTC(2026, 11, 15, 12, 0, 0)
    const exp = new Date(base + 125_000).toISOString()
    expect(formatCountdown(exp, base)).toBe('02:05')
    expect(tronExplorerTxUrl('sim_123')).toBeNull()
    expect(tronExplorerTxUrl('abc123')).toBe('https://tronscan.org/#/transaction/abc123')
  })
})

describe('DESIGN.md component requirements', () => {
  it('renders StatusBadge with explicit text labels', () => {
    render(<StatusBadge status="confirming" />)
    expect(screen.getByText('Confirming')).toBeInTheDocument()
  })

  it('CreateCampaignDialog exposes only two URL inputs and validates them', async () => {
    const user = userEvent.setup()
    renderWithProviders(
      <CreateCampaignDialog open onOpenChange={vi.fn()} onCreated={vi.fn()} />,
    )
    const inputs = screen.getAllByRole('textbox')
    expect(inputs).toHaveLength(2)
    expect(screen.getByLabelText('Website URL')).toBeInTheDocument()
    expect(screen.getByLabelText('Destination URL')).toBeInTheDocument()

    await user.type(screen.getByLabelText('Website URL'), 'not-a-url')
    await user.click(screen.getByRole('button', { name: 'Create Campaign' }))
    const errs = await screen.findAllByText(/Enter a valid URL/i)
    expect(errs).toHaveLength(2)
  })

  it('flags legal drafts for operator review before production', () => {
    renderWithProviders(<LegalPage kind="terms" />)
    expect(screen.getByText(/Operator Review Required Before Production/i)).toBeInTheDocument()
  })

  it('renders public landing page CTA links', () => {
    renderWithProviders(<LandingPage />)
    expect(screen.getByRole('link', { name: /Create account/i })).toHaveAttribute('href', '/register')
    expect(screen.getByRole('link', { name: /View pricing/i })).toHaveAttribute('href', '/pricing')
  })
})
