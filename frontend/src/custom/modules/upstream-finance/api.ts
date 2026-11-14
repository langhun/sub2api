import { apiClient } from '@/api/client'

export interface UpstreamBalanceResponse {
  account_id: number
  upstream: string
  status: 'ok' | 'unavailable' | 'failed'
  source?: string
  amount?: number
  raw_quota?: number
  quota_per_unit?: number
  display_type?: string
  currency_symbol?: string
  updated_at: string
  multiplier_status: 'not_exposed' | 'ok'
  multiplier?: number
  message?: string
  newapi_rate?: {
    status: 'observed' | 'unavailable'
    value?: number
    source?: string
    group?: string
    model?: string
    observed_at?: string
    reason?: string
  }
}

export async function getUpstreamBalance(accountID: number, force = false): Promise<UpstreamBalanceResponse> {
  const { data } = await apiClient.get<UpstreamBalanceResponse>(
    `/custom/admin/upstream-finance/accounts/${accountID}/balance`,
    { params: force ? { refresh: '1' } : undefined }
  )
  return data
}
