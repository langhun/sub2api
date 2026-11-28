import { apiClient } from '@/api/client'

export interface UpstreamBillingData {
  object: 'sub2api.key_billing'
  schema_version: 1
  billing_scope: 'token'
  group_rate_multiplier: number
  user_rate_multiplier?: number
  resolved_rate_multiplier: number
  peak_rate_enabled: boolean
  peak_start?: string
  peak_end?: string
  peak_rate_multiplier?: number
  applied_peak_multiplier?: number
  effective_rate_multiplier: number
  timezone?: string
  observed_at: string
}

export type UpstreamBillingProbeStatus = 'ok' | 'unsupported' | 'failed'

export interface UpstreamBillingProbeSnapshot {
  status: UpstreamBillingProbeStatus
  data?: UpstreamBillingData
  received_at?: string
  fresh_until?: string
  last_attempt_at: string
  next_probe_at: string
  failure_count?: number
  http_status?: number
  last_error?: string
  synced_rate_multiplier?: number
}

export interface UpstreamBillingProbeSettings {
  enabled: boolean
  interval_minutes: number
}

export interface UpstreamBillingProbeResult {
  account_id: number
  snapshot?: UpstreamBillingProbeSnapshot
  error?: string
}

export interface UpstreamBillingRateSnapshotItem {
  account_id: number
  snapshot?: UpstreamBillingProbeSnapshot | null
}

export interface UpstreamBillingRatesResponse {
  items: UpstreamBillingRateSnapshotItem[]
  total: number
  page: number
  page_size: number
}

const probeRequests = new Map<number, Promise<UpstreamBillingProbeResult>>()

export async function getUpstreamBillingProbeSettings(): Promise<UpstreamBillingProbeSettings> {
  const { data } = await apiClient.get<UpstreamBillingProbeSettings>('/admin/accounts/upstream-billing-probe/settings')
  return data
}

export async function updateUpstreamBillingProbeSettings(settings: UpstreamBillingProbeSettings): Promise<UpstreamBillingProbeSettings> {
  const { data } = await apiClient.put<UpstreamBillingProbeSettings>('/admin/accounts/upstream-billing-probe/settings', settings)
  return data
}

export async function setUpstreamBillingProbeEnabled(id: number, enabled: boolean): Promise<void> {
  await apiClient.put(`/admin/accounts/${id}/upstream-billing-probe`, { enabled })
}

export async function probeUpstreamBilling(id: number): Promise<UpstreamBillingProbeResult> {
  const pending = probeRequests.get(id)
  if (pending) return pending
  const request = apiClient.post<UpstreamBillingProbeResult>(`/admin/accounts/${id}/upstream-billing-probe`)
    .then(({ data }) => data)
    .finally(() => probeRequests.delete(id))
  probeRequests.set(id, request)
  return request
}

export async function probeUpstreamBillingBatch(accountIds: number[]): Promise<UpstreamBillingProbeResult[]> {
  const { data } = await apiClient.post<{ results: UpstreamBillingProbeResult[] }>(
    '/admin/accounts/upstream-billing-probe/batch', { account_ids: accountIds }
  )
  return data.results
}

export async function getUpstreamBillingRates(page: number, pageSize: number, filters: Record<string, string>, options?: { etag?: string | null; signal?: AbortSignal }) {
  const response = await apiClient.get<UpstreamBillingRatesResponse>('/admin/accounts/upstream-billing-rates', {
    params: { page, page_size: pageSize, ...filters },
    headers: options?.etag ? { 'If-None-Match': options.etag } : undefined,
    signal: options?.signal,
    validateStatus: (value) => value === 304 || (value >= 200 && value < 300)
  })
  const etag = typeof response.headers?.etag === 'string' ? response.headers.etag : null
  return { data: response.status === 304 ? null : response.data, etag, notModified: response.status === 304 }
}
