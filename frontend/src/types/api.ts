export type UserRole = 'customer' | 'administrator'
export type UserStatus = 'pending' | 'active' | 'suspended'
export type PlanDuration = 'daily' | 'weekly' | 'monthly'
export type CampaignStatus = 'active' | 'paused' | 'expired' | 'suspended' | 'deleted'
export type SubscriptionStatus = 'pending' | 'active' | 'expired' | 'cancelled' | 'suspended'
export type InvoiceStatus =
  | 'pending'
  | 'detected'
  | 'confirming'
  | 'confirmed'
  | 'underpaid'
  | 'overpaid'
  | 'expired'
  | 'failed'
  | 'manual_review'
  | 'cancelled'

export interface User {
  id: string
  email: string
  display_name: string
  role: UserRole
  status: UserStatus
  email_verified_at: string | null
  totp_enabled: boolean
  created_at: string
}

export interface Plan {
  id: string
  code: string
  display_name: string
  duration: PlanDuration
  duration_seconds: number
  campaign_limit: number | null
  price_micro: number
  enabled: boolean
  display_order: number
  created_at: string
  updated_at: string
}

export interface Subscription {
  id: string
  plan_id: string | null
  status: SubscriptionStatus
  campaign_limit: number | null
  duration_seconds: number
  price_micro: number
  plan_name: string
  starts_at: string | null
  expires_at: string | null
  pending_plan_name?: string
  pending_campaign_limit: number | null
  pending_duration_seconds: number | null
  pending_starts_at: string | null
  source: 'payment' | 'admin'
  created_at: string
}

export interface Campaign {
  id: string
  user_id: string
  public_id: string
  name: string
  website_url: string
  destination_url: string
  status: CampaignStatus
  visits: number
  created_at: string
  updated_at: string
}

export interface CampaignIntegration {
  public_id: string
  key_id: string
  secret: string
  secret_hint: string
  website_url: string
  destination_url: string
  status: CampaignStatus
  api_base: string
  snippet: string
}

export interface TrafficPoint {
  bucket: string
  visits: number
  destination_visits: number
}

export interface DimensionBucket {
  value: string
  visits: number
}

export interface CampaignStats {
  visits: number
  destination_visits: number
  blocked: number
  daily: TrafficPoint[]
  hourly: TrafficPoint[]
  countries: DimensionBucket[]
  devices: DimensionBucket[]
  browsers: DimensionBucket[]
}

export interface PlanSnapshot {
  plan_id: string
  code: string
  name: string
  duration: PlanDuration
  duration_seconds: number
  campaign_limit: number | null
  price_micro: number
}

export interface ChainTx {
  id: string
  tx_id: string
  amount_micro: number
  confirmations: number
  success: boolean
  removed: boolean
  block_time: string
}

export interface Invoice {
  id: string
  user_id: string
  plan_id: string | null
  status: InvoiceStatus
  amount_micro: number
  received_micro: number
  network: string
  token_contract: string
  deposit_address: string
  expires_at: string
  plan_snapshot: PlanSnapshot
  confirmed_at: string | null
  created_at: string
  transactions?: ChainTx[]
}

export interface Announcement {
  id: string
  title: string
  body: string
  audience: 'all' | 'customers' | 'administrators'
  published: boolean
  created_at: string
}

export interface CustomerOverview {
  subscription: Subscription | null
  campaigns_total: number
  campaigns_active: number
  visits: number
  capacity: number | null
  remaining: number | null
  recent_campaigns: Campaign[]
  announcements: Announcement[]
}

export interface PublicSettings {
  app_name: string
  support_email: string
  maintenance_mode: boolean
  payment_network: string
  payment_provider: string
  token_symbol: string
  confirmation_policy?: number
}

export interface BackgroundJob {
  name: string
  last_started_at: string | null
  last_finished_at: string | null
  last_success_at: string | null
  last_error: string
}

export interface SystemHealth {
  database: boolean
  redis: boolean
  worker_heartbeat: string
  jobs: BackgroundJob[]
  sweep_enabled: boolean
}

export interface AdminOverview {
  users: number
  active_subscribers: number
  campaigns: number
  confirmed_revenue_micro: number
  confirmed_revenue: string
  pending_payments: number
  subscription_distribution: Record<string, number>
  recent_invoices: Invoice[]
  health: SystemHealth
}

export interface WalletAddress {
  address: string
  status: 'available' | 'assigned' | 'retired'
  derivation_index: number
  created_at: string
}

export interface WalletsResponse {
  addresses: WalletAddress[]
  counts?: {
    available: number
    assigned: number
    retired: number
  }
  sweep_enabled: boolean
  provider: string
}

export interface IPListEntry {
  id: string
  cidr: string
  note: string
  created_at: string
}

export interface IPImportRecord {
  id: string
  list_type: 'block' | 'allow'
  actor_id: string | null
  inserted: number
  duplicates: number
  invalid: number
  created_at: string
}

export interface AuditLogEntry {
  id: number
  actor_id: string | null
  action: string
  target_type: string
  target_id: string
  metadata: Record<string, unknown>
  created_at: string
}

export interface AdminSettings {
  app_name: string
  maintenance_mode: boolean
  retention_days: number
  invoice_ttl_minutes: number
  login_rate_limit: number
  integration_rate_limit: number
  support_email: string
  payment_provider: string
  wallet_provider: string
  treasury_configured: boolean
  sweep_enabled: boolean
}
