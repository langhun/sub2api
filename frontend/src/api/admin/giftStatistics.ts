import { apiClient } from '../client'

export type GiftSource = 'normal' | 'luck' | 'blindbox' | 'online' | 'admin'
export type GiftKind = 'grant' | 'recovery' | 'loss'

export interface GiftAmounts {
  granted: string
  recovered: string
  net: string
}

export interface GiftUser extends GiftAmounts {
  id: number
  username: string
  email: string
  deleted: boolean
}

export interface GiftEvent {
  reference: string
  original_id: number | null
  occurred_at: string
  source: GiftSource
  kind: GiftKind
  amount: string
  principal: string | null
  reversible: string | null
  notes: string
}

export interface GiftStatistics {
  totals: GiftAmounts & { users: number }
  sources: Partial<Record<GiftSource, string>>
  luck_loss: string
  users: GiftUser[]
  user_count: number
  coverage: {
    normal_from: string | null
    luck_from: string | null
    online_from: string | null
    admin_from: string | null
    disputed_orders: number
    unknown_refunds: number
  }
}

export interface UserGiftStatistics {
  totals: GiftAmounts & { luck_loss: string }
  items: GiftEvent[]
  count: number
}

export interface GiftFilters {
  source?: GiftSource
  from?: string
  to?: string
  search?: string
  page: number
  page_size: number
}

const path = '/admin/gift-statistics'

export async function getGiftStatistics(params: GiftFilters, signal?: AbortSignal): Promise<GiftStatistics> {
  const { data } = await apiClient.get<GiftStatistics>(path, { params, signal })
  return data
}

export async function getUserGiftStatistics(id: number, params: GiftFilters, signal?: AbortSignal): Promise<UserGiftStatistics> {
  const { data } = await apiClient.get<UserGiftStatistics>(`${path}/users/${id}`, { params, signal })
  return data
}

export async function reverseRechargeGift(id: number, amount: string, notes: string, requestKey: string): Promise<void> {
  await apiClient.post(`${path}/admin-grants/${id}/reverse`, { amount, notes }, { headers: { 'Idempotency-Key': requestKey } })
}
