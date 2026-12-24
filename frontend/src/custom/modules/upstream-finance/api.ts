import { apiClient } from '@/api/client'

export interface UpstreamBalanceResponse {
  account_id: number
  wallet_id?: string
  upstream: string
  status: 'ok' | 'unavailable' | 'failed' | 'pending'
  refresh_failed?: boolean
  source?: string
  amount?: number
  raw_quota?: number
  quota_per_unit?: number
  display_type?: string
  currency_symbol?: string
  key_quota?: number
  key_unlimited?: boolean
  subscription_remaining?: number
  subscription_unlimited?: boolean
  reason?: string
  updated_at: string
  checked_at?: string
  multiplier_status: 'not_exposed' | 'ok'
  multiplier?: number
  message?: string
}

export interface NewAPIRateObservation {
  status: 'observed' | 'unavailable'
  value?: number
  source?: string
  group?: string
  model?: string
  observed_at?: string
  reason?: string
  /** Public /api/pricing ratio for the exact billed group, for comparison only. */
  public_group_rate?: number
  public_rate_at?: string
  public_rate_reason?: string
}

export async function getUpstreamBalance(accountID: number, force = false): Promise<UpstreamBalanceResponse> {
  const { data } = await apiClient.get<UpstreamBalanceResponse>(
    `/custom/admin/upstream-finance/accounts/${accountID}/balance`,
    { params: force ? { refresh: '1' } : undefined }
  )
  return data
}

export async function getUpstreamBalances(ids: number[]): Promise<UpstreamBalanceResponse[]> {
  const { data } = await apiClient.get<{ items: UpstreamBalanceResponse[] }>(
    '/custom/admin/upstream-finance/balances', { params: { account_ids: ids.join(',') } }
  )
  return data.items
}

export async function getUpstreamRate(id: number): Promise<NewAPIRateObservation> {
  const { data } = await apiClient.get<NewAPIRateObservation>(`/custom/admin/upstream-finance/accounts/${id}/rate`, { params: { refresh: '1' } })
  return data
}
