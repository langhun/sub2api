import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { opsAPI } from '@/api/admin/ops'
import OpsDashboardHeader from '../OpsDashboardHeader.vue'
import type { OpsDashboardOverview } from '@/api/admin/ops'

vi.mock('@/api', () => ({ adminAPI: { groups: { getAll: vi.fn().mockResolvedValue([]) } } }))
vi.mock('@/api/admin/ops', () => ({ opsAPI: { getRealtimeTrafficSummary: vi.fn().mockResolvedValue({ enabled: true, summary: null }) } }))
vi.mock('@/stores', () => ({ useAdminSettingsStore: () => ({ opsRealtimeMonitoringEnabled: true, setOpsRealtimeMonitoringEnabledLocal: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) => params ? `${key}:${JSON.stringify(params)}` : key,
    locale: { value: 'en-US' }
  })
}))

const overview = { tps: { avg: 242.7 } } as OpsDashboardOverview
function mountHeader(value = overview) {
  return mount(OpsDashboardHeader, {
    props: { overview: value, platform: '', groupId: null, timeRange: '1h', queryMode: 'auto', loading: false, lastUpdated: null },
    global: { stubs: { Select: true, HelpTooltip: true, BaseDialog: true, Icon: true } }
  })
}

describe('OpsDashboardHeader output TPS', () => {
  it('separates the health score from realtime traffic without a rounded divider', async () => {
    const wrapper = mountHeader()
    await flushPromises()

    const healthPanel = wrapper.get('[data-testid="ops-health-score-panel"]')
    expect(healthPanel.classes()).toContain('md:pr-6')
    expect(healthPanel.classes().some((className) => className.includes('border-r'))).toBe(false)

    wrapper.unmount()
  })

  it('compacts large realtime peak and average rates in the narrow two-column summary', async () => {
    vi.mocked(opsAPI.getRealtimeTrafficSummary).mockResolvedValueOnce({
      enabled: true,
      summary: {
        window: '1min',
        start_time: '',
        end_time: '',
        platform: '',
        qps: { current: 42.1, peak: 58.4, avg: 38.7 },
        tps: { current: 128400, peak: 176200, avg: 168000 }
      }
    })

    const wrapper = mountHeader()
    await flushPromises()

    expect(wrapper.get('[data-testid="realtime-tps-peak"]').text()).toBe('176.2K')
    expect(wrapper.get('[data-testid="realtime-tps-average"]').text()).toBe('168K')
    expect(wrapper.get('[data-testid="realtime-tps-peak"]').text()).not.toContain('176200')
    expect(wrapper.get('[data-testid="realtime-tps-average"]').text()).not.toContain('168000')

    expect(wrapper.get('[data-testid="ops-realtime-traffic-panel"]').classes()).toContain('min-w-0')
    expect(wrapper.get('[data-testid="realtime-tps-peak"]').element.parentElement?.className).toContain('flex-wrap')
    expect(wrapper.get('[data-testid="realtime-tps-average"]').element.parentElement?.className).toContain('flex-wrap')
    wrapper.unmount()
  })

  it('shows per-request P50, slower-tail percentiles and sample count separately from traffic TPS', async () => {
    const wrapper = mountHeader({ ...overview, output_tps: { p5: 2.35, p10: 3.7, p50: 55, avg: 277.75, sample_count: 4 } })
    await flushPromises()
    const card = wrapper.get('[data-testid="output-tps-card"]')
    expect(card.get('[data-testid="output-tps-p50"]').text()).toBe('55.0')
    expect(card.get('[data-testid="output-tps-p5"]').text()).toBe('2.4')
    expect(card.get('[data-testid="output-tps-p10"]').text()).toBe('3.7')
    expect(card.get('[data-testid="output-tps-avg"]').text()).toBe('277.8')
    expect(card.get('[data-testid="output-tps-samples"]').text()).toContain('4')
    expect(card.text()).toContain('tok/s (P50)')
    expect(card.text()).not.toContain('242.7')
    await wrapper.setProps({ fullscreen: true, overview: { ...overview, output_tps: { p5: 0.01, p10: 0.02, p50: 0.04, avg: 0.05, sample_count: 1 } } })
    expect(card.get('[data-testid="output-tps-p50"]').text()).toBe('0.0')
    expect(card.get('[data-testid="output-tps-samples"]').text()).toContain('1')
    wrapper.unmount()
  })

  it.each([undefined, null, { p5: null, p10: null, p50: null, avg: null, sample_count: 0 }])('shows missing output TPS as unavailable, not zero: %s', async (output_tps) => {
    const wrapper = mountHeader({ ...overview, output_tps })
    await flushPromises()
    for (const metric of ['p5', 'p10', 'p50', 'avg']) {
      expect(wrapper.get(`[data-testid="output-tps-${metric}"]`).text()).toBe('—')
    }
    expect(wrapper.get('[data-testid="output-tps-samples"]').text()).toContain(output_tps == null ? '—' : '0')
    wrapper.unmount()
  })

})
