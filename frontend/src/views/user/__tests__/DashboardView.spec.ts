import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import DashboardView from '../DashboardView.vue'
import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'
import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import type { TrendDataPoint } from '@/types'

const api = vi.hoisted(() => ({
  refreshUser: vi.fn(), getDashboardStats: vi.fn(), getDashboardTrend: vi.fn(),
  getDashboardModels: vi.fn(), getByDateRange: vi.fn(), query: vi.fn(), getMyPlatformQuotas: vi.fn()
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ user: { balance: 12 }, isSimpleMode: false, refreshUser: api.refreshUser })
}))
vi.mock('@/api/usage', () => ({ usageAPI: api }))
vi.mock('@/api/user', () => ({ getMyPlatformQuotas: api.getMyPlatformQuotas }))

enableAutoUnmount(afterEach)

function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>(done => { resolve = done })
  return { promise, resolve }
}

function render() {
  return mount(DashboardView, {
    global: {
      plugins: [createI18n({ legacy: false, locale: 'en', missing: (_locale, key) => key })],
      stubs: {
        AppLayout: { template: '<main><slot /></main>' }, UserDashboardQuickActions: true,
        UserDashboardStats: true, DateRangePicker: true, Select: true, Doughnut: true,
        TokenUsageTrend: true, UserDashboardRecentUsage: true
      }
    }
  })
}

describe('user dashboard first paint', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    api.refreshUser.mockResolvedValue({ balance: 12 })
    api.getDashboardStats.mockResolvedValue({ total_api_keys: 8 })
    api.getDashboardTrend.mockResolvedValue({ trend: [] })
    api.getDashboardModels.mockResolvedValue({ models: [] })
    api.getByDateRange.mockResolvedValue({ items: [] })
    api.query.mockResolvedValue({ items: [] })
    api.getMyPlatformQuotas.mockResolvedValue({ platform_quotas: [] })
  })

  it('renders statistics while the user profile request is still pending', async () => {
    api.refreshUser.mockReturnValue(deferred<unknown>().promise)
    const wrapper = render()
    await flushPromises()

    expect(wrapper.getComponent(UserDashboardStats).props('stats')).toEqual({ total_api_keys: 8 })
    expect(wrapper.getComponent(UserDashboardStats).props('balance')).toBe(12)
  })

  it('shows quick actions and requests only the five displayed records while statistics load', async () => {
    api.getDashboardStats.mockReturnValue(deferred<unknown>().promise)
    const records = [{ id: 1 }, { id: 2 }]
    api.query.mockResolvedValue({ items: records })
    const wrapper = render()
    await flushPromises()

    expect(wrapper.findComponent(UserDashboardStats).exists()).toBe(false)
    expect(wrapper.findComponent(UserDashboardQuickActions).exists()).toBe(true)
    expect(wrapper.getComponent(UserDashboardRecentUsage).props('data')).toEqual(records)
    expect(api.query).toHaveBeenCalledWith(expect.objectContaining({ page: 1, page_size: 5 }))
  })

  it('retries failed statistics without reloading the other sections', async () => {
    api.getDashboardStats.mockRejectedValueOnce(new Error('stats unavailable'))
    const wrapper = render()
    await flushPromises()

    expect(wrapper.findComponent(UserDashboardStats).exists()).toBe(false)
    expect(wrapper.findComponent(UserDashboardCharts).exists()).toBe(true)
    const retry = wrapper.findAll('button').find(button => button.text() === 'common.tryAgain')
    expect(retry).toBeDefined()
    await retry!.trigger('click')
    await flushPromises()

    expect(wrapper.getComponent(UserDashboardStats).props('stats')).toEqual({ total_api_keys: 8 })
    expect(api.getDashboardTrend).toHaveBeenCalledTimes(1)
  })

  it('renders the trend while the model distribution request is pending', async () => {
    const trend: TrendDataPoint[] = [{
      date: '2026-11-30', requests: 1, input_tokens: 12, output_tokens: 5,
      cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 17, cost: 0.2, actual_cost: 0.1
    }]
    api.getDashboardTrend.mockResolvedValue({ trend })
    api.getDashboardModels.mockReturnValue(deferred<unknown>().promise)
    const wrapper = render()
    await flushPromises()

    expect(wrapper.getComponent(TokenUsageTrend).props('trendData')).toEqual(trend)
    expect(wrapper.getComponent(TokenUsageTrend).props('loading')).toBe(false)
  })

  it('keeps the current trend when a previous date range finishes last', async () => {
    const oldTrend = deferred<{ trend: TrendDataPoint[] }>()
    api.getDashboardTrend.mockReturnValueOnce(oldTrend.promise)
    const wrapper = render()
    await flushPromises()
    const charts = wrapper.getComponent(UserDashboardCharts)
    charts.vm.$emit('update:startDate', '2026-11-28')
    charts.vm.$emit('dateRangeChange')
    await flushPromises()

    oldTrend.resolve({
      trend: [{
        date: '2026-11-29', requests: 1, input_tokens: 12, output_tokens: 5,
        cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 17, cost: 0.2, actual_cost: 0.1
      }]
    })
    await flushPromises()

    expect(wrapper.getComponent(TokenUsageTrend).props('trendData')).toEqual([])
  })
})
