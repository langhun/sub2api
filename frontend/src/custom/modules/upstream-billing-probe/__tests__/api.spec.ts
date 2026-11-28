import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post, put } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn()
}))

vi.mock('@/api/client', () => ({
  apiClient: { get, post, put }
}))

import {
  getUpstreamBillingRates,
  getUpstreamBillingProbeSettings,
  probeUpstreamBilling,
  probeUpstreamBillingBatch,
  setUpstreamBillingProbeEnabled,
  updateUpstreamBillingProbeSettings
} from '../api'

describe('admin account upstream billing probe API', () => {
  beforeEach(() => {
    get.mockReset()
    post.mockReset()
    put.mockReset()
  })

  it('reads and updates global settings', async () => {
    const settings = { enabled: true, interval_minutes: 30 }
    get.mockResolvedValueOnce({ data: settings })
    put.mockResolvedValueOnce({ data: settings })

    await expect(getUpstreamBillingProbeSettings()).resolves.toEqual(settings)
    await expect(updateUpstreamBillingProbeSettings(settings)).resolves.toEqual(settings)
    expect(get).toHaveBeenCalledWith('/admin/accounts/upstream-billing-probe/settings')
    expect(put).toHaveBeenCalledWith('/admin/accounts/upstream-billing-probe/settings', settings)
  })

  it('uses dedicated account and batch endpoints', async () => {
    const result = { account_id: 7, snapshot: { status: 'unsupported' } }
    put.mockResolvedValueOnce({ data: {} })
    post.mockResolvedValueOnce({ data: result })
    post.mockResolvedValueOnce({ data: { results: [result] } })

    await setUpstreamBillingProbeEnabled(7, true)
    await expect(probeUpstreamBilling(7)).resolves.toEqual(result)
    await expect(probeUpstreamBillingBatch([7])).resolves.toEqual([result])

    expect(put).toHaveBeenCalledWith('/admin/accounts/7/upstream-billing-probe', { enabled: true })
    expect(post).toHaveBeenNthCalledWith(1, '/admin/accounts/7/upstream-billing-probe')
    expect(post).toHaveBeenNthCalledWith(2, '/admin/accounts/upstream-billing-probe/batch', { account_ids: [7] })
  })

  it('uses the historical rate endpoint and does not duplicate a pending manual probe', async () => {
    get.mockResolvedValueOnce({ data: { items: [], total: 0 }, status: 200, headers: { etag: 'rate-tag' } })
    let resolveProbe!: (value: { data: { account_id: number } }) => void
    post.mockReturnValueOnce(new Promise(resolve => { resolveProbe = resolve }))

    const first = probeUpstreamBilling(91)
    const second = probeUpstreamBilling(91)
    expect(post).toHaveBeenCalledTimes(1)
    resolveProbe({ data: { account_id: 91 } })
    await expect(Promise.all([first, second])).resolves.toEqual([{ account_id: 91 }, { account_id: 91 }])

    await getUpstreamBillingRates(2, 25, { platform: 'openai' }, { etag: 'old-tag' })
    expect(get).toHaveBeenCalledWith('/admin/accounts/upstream-billing-rates', expect.objectContaining({
      params: { page: 2, page_size: 25, platform: 'openai' },
      headers: { 'If-None-Match': 'old-tag' }
    }))
  })
})
