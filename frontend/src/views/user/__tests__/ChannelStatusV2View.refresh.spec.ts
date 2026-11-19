import { flushPromises, shallowMount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import * as api from '@/api/channelMonitorV2'
import type { MonitorCoverage, MonitorErrorRow, MonitorSnapshot } from '@/api/channelMonitorV2'
import ChannelStatusV2View from '../ChannelStatusV2View.vue'

const { showError } = vi.hoisted(() => ({ showError: vi.fn() }))
vi.mock('@/api/channelMonitorV2')
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAdmin: true }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError }) }))
vi.mock('vue-router', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRoute: () => ({ query: {} }),
  useRouter: () => ({ replace: vi.fn() }),
}))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key, te: () => true, locale: { value: 'en' } }),
}))

const coverage: MonitorCoverage = {
  requested_start: '2026-09-01T00:00:00Z',
  coverage_start: '2026-09-01T00:00:00Z',
  data_through: '2026-09-01T00:04:00Z',
  computed_at: '2026-09-01T00:04:00Z',
  aggregation_lag_seconds: 0,
  coverage_complete: true,
  bucket_seconds: 60,
}
const latency = { sample_count: 0, p50_ms: null, p95_ms: null, avg_ms: null }
const snapshot: MonitorSnapshot = {
  config: {
    version: 1, enabled: true, refresh_interval_seconds: 60, platforms: [], group_ids: [],
    health_thresholds: {
      minimum_sample: 1, warning_error_rate: 0.05, critical_error_rate: 0.1,
      target_ttft_ms: 100, warning_ttft_ms: 500, critical_ttft_ms: 1000,
      warning_cache_rate: 0.5, critical_cache_rate: 0.25, error_weight: 1, ttft_weight: 1, cache_weight: 1,
    },
  },
  coverage,
  metrics: {
    success_requests: 0, error_requests: 0, request_count: 0, token_count: 0,
    rpm: 0, tpm: 0, error_rate: 0, cache_rate: 0, cache_rate_numerator: 0, cache_rate_denominator: 0,
    ttft: latency, duration: latency,
  },
  health: { overall: 'unknown', error_rate: 'unknown', ttft: 'unknown', minimum_sample: 1 },
  trend: [],
}

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (error: Error) => void
  const promise = new Promise<T>((done, fail) => { resolve = done; reject = fail })
  return { promise, resolve, reject }
}

function errorRows(category: string): { coverage: MonitorCoverage; items: MonitorErrorRow[] } {
  return { coverage, items: [{ category, count: 5, rate: 0.1 }] }
}

function mountView() {
  return shallowMount(ChannelStatusV2View, {
    global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } },
  })
}

const getDimensions = vi.mocked(api.getDimensions)
const getSnapshot = vi.mocked(api.getSnapshot)
const getMatrix = vi.mocked(api.getMatrix)
const getModels = vi.mocked(api.getModels)
const getErrors = vi.mocked(api.getErrors)
let wrapper: ReturnType<typeof mountView>
let hidden = false

function selectTab(index: number) {
  return wrapper.findAll('[role="tab"]')[index].trigger('click')
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.resetAllMocks()
  hidden = false
  vi.spyOn(document, 'hidden', 'get').mockImplementation(() => hidden)
  getDimensions.mockResolvedValue({ platforms: [], groups: [], models: [] })
  getSnapshot.mockResolvedValue(snapshot)
  getMatrix.mockResolvedValue({ coverage, group_by: 'platform_group', items: [] })
  getModels.mockResolvedValue({ coverage, items: [] })
  getErrors.mockResolvedValue(errorRows('timeout'))
  vi.mocked(api.getUsers).mockResolvedValue({ coverage, items: [] })
})

afterEach(() => {
  wrapper?.unmount()
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('channel status v2 requests', () => {
  it('skips automatic refresh while hidden and resumes at the next visible interval', async () => {
    wrapper = mountView()
    await flushPromises()

    hidden = true
    await vi.advanceTimersByTimeAsync(120_000)
    expect(getSnapshot).toHaveBeenCalledTimes(1)

    hidden = false
    await vi.advanceTimersByTimeAsync(60_000)
    expect(getSnapshot).toHaveBeenCalledTimes(2)
  })

  it('does not start an automatic refresh while the selected tab is loading', async () => {
    const pendingErrors = deferred<ReturnType<typeof errorRows>>()
    getErrors.mockReturnValueOnce(pendingErrors.promise)
    wrapper = mountView()
    await flushPromises()
    await selectTab(1)

    await vi.advanceTimersByTimeAsync(60_000)
    expect(getSnapshot).toHaveBeenCalledTimes(1)

    pendingErrors.resolve(errorRows('timeout'))
    await flushPromises()
    await vi.advanceTimersByTimeAsync(60_000)
    expect(getSnapshot).toHaveBeenCalledTimes(2)
  })

  it('does not repeat a selected-tab request when a silent refresh is completing', async () => {
    const pendingSnapshot = deferred<MonitorSnapshot>()
    wrapper = mountView()
    await flushPromises()
    getSnapshot.mockReturnValueOnce(pendingSnapshot.promise)
    await vi.advanceTimersByTimeAsync(60_000)
    await selectTab(1)
    await flushPromises()
    expect(wrapper.text()).toContain('channelMonitorV2.errorCategories.timeout')

    pendingSnapshot.resolve(snapshot)
    await flushPromises()
    expect(getErrors).toHaveBeenCalledTimes(1)
  })

  it('waits for the shared selected-tab request before completing a refresh', async () => {
    const pendingSnapshot = deferred<MonitorSnapshot>()
    const pendingErrors = deferred<ReturnType<typeof errorRows>>()
    wrapper = mountView()
    await flushPromises()
    getSnapshot.mockReturnValueOnce(pendingSnapshot.promise)
    getErrors.mockReturnValueOnce(pendingErrors.promise)
    await vi.advanceTimersByTimeAsync(60_000)
    await selectTab(1)

    pendingSnapshot.resolve(snapshot)
    await flushPromises()
    expect(getErrors).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('channelMonitorV2.updating')

    pendingErrors.resolve(errorRows('timeout'))
    await flushPromises()
    expect(wrapper.text()).not.toContain('channelMonitorV2.updating')
    expect(wrapper.text()).toContain('channelMonitorV2.errorCategories.timeout')
  })

  it('discards a late response for the same tab after selecting a newer range', async () => {
    const oldErrors = deferred<ReturnType<typeof errorRows>>()
    getErrors.mockReturnValueOnce(oldErrors.promise).mockResolvedValueOnce(errorRows('upstream_5xx'))
    wrapper = mountView()
    await flushPromises()
    await selectTab(1)
    const dayRange = wrapper.findAll('button').find((button) => button.text() === 'channelMonitorV2.ranges.24h')!
    await dayRange.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('channelMonitorV2.errorCategories.upstream_5xx')

    oldErrors.resolve(errorRows('timeout'))
    await flushPromises()
    expect(wrapper.text()).toContain('channelMonitorV2.errorCategories.upstream_5xx')
    expect(wrapper.text()).not.toContain('channelMonitorV2.errorCategories.timeout')
  })

  it('ignores a late abandoned-tab failure and keeps the selected tab loading', async () => {
    const oldErrors = deferred<ReturnType<typeof errorRows>>()
    const currentModels = deferred<Awaited<ReturnType<typeof api.getModels>>>()
    wrapper = mountView()
    await flushPromises()
    getErrors.mockReturnValueOnce(oldErrors.promise)
    getModels.mockReturnValueOnce(currentModels.promise)
    await selectTab(1)
    await selectTab(0)

    oldErrors.reject(new Error('late error'))
    await flushPromises()
    expect(showError).not.toHaveBeenCalled()
    expect(wrapper.get('.empty-state').text()).toBe('common.loading')

    currentModels.resolve({ coverage, items: [] })
    await flushPromises()
    expect(wrapper.get('.empty-state').text()).toContain('channelMonitorV2.empty.title')
  })

  it('keeps manual refresh available while automatic refresh is paused', async () => {
    wrapper = mountView()
    await flushPromises()

    hidden = true
    await wrapper.get('button[title="common.refresh"]').trigger('click')
    await flushPromises()

    expect(getDimensions).toHaveBeenCalledTimes(2)
    expect(getSnapshot).toHaveBeenCalledTimes(2)
    expect(getModels).toHaveBeenCalledTimes(2)
  })
})
