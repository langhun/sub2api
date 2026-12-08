const i18nT = (key: string, params?: Record<string, unknown>) => {
  const map: Record<string, string> = {
    'channelMonitorV2.matrix.title': '色块矩阵',
    'channelMonitorV2.matrix.description': '趋势色块视图',
    'channelMonitorV2.bucket.minutes': '{count}分钟',
    'channelMonitorV2.matrix.wheelZoomX': '滚轮缩放横向',
    'channelMonitorV2.matrix.resetZoom': '重置缩放',
    'channelMonitorV2.matrix.dimension': '维度',
    'channelMonitorV2.metrics.successRate': '成功率',
    'channelMonitorV2.metrics.ttft': '首 Token',
    'channelMonitorV2.metrics.tps': '每秒 Token',
    'channelMonitorV2.metrics.cacheRate': '缓存率',
    'channelMonitorV2ActiveProbes.display.latencyHeader': '延迟 P50',
    'channelMonitorV2ActiveProbes.display.latencyValue': '延迟 {value}',
    'channelMonitorV2ActiveProbes.display.unavailable': '未采样',
    'channelMonitorV2ActiveProbes.display.cacheUnavailable': '—',
    'channelMonitorV2.matrix.scoreLine': '评分 {score}',
    'channelMonitorV2.matrix.notScored': '暂未评分',
    'channelMonitorV2.metrics.successRateValue': '成功率 {value}',
    'channelMonitorV2.metrics.errorRateValue': '错误率 {value}',
    'channelMonitorV2.metrics.rpmValue': 'RPM {value}',
    'channelMonitorV2.metrics.tpmValue': 'TPM {value}',
    'channelMonitorV2.metrics.tpsValue': '每秒 Token {value}',
    'channelMonitorV2.metrics.ttftValue': '首 Token {value}',
    'channelMonitorV2.metrics.durationValue': '时长 {value}',
    'channelMonitorV2.metrics.cacheRateValue': '缓存率 {value}',
    'channelMonitorV2.matrix.noTraffic': '无流量',
    'channelMonitorV2.matrix.legendAria': '图例',
    'channelMonitorV2.matrix.bad': '差',
    'channelMonitorV2.matrix.good': '好',
    'channelMonitorV2.matrix.healthyLegend': '健康',
    'channelMonitorV2.matrix.warningLegend': '警告',
    'channelMonitorV2.matrix.criticalLegend': '异常',
    'channelMonitorV2.matrix.observedLegend': '成功率 100%，暂未评分',
    'channelMonitorV2.matrix.unknownLegend': '未知',
  }
  const template = map[key] || key
  return template.replace(/\{(\w+)\}/g, (_, name) => String(params?.[name] ?? ''))
}

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: i18nT,
      te: (key: string) => key.startsWith('channelMonitorV2.'),
      locale: { value: 'zh' },
    }),
  }
})

import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import RelayPulseMatrix from '../RelayPulseMatrix.vue'
import type { MonitorHealth, MonitorMetric } from '@/api/channelMonitorV2'

enableAutoUnmount(afterEach)

const health: MonitorHealth = {
  overall: 'warning',
  error_rate: 'warning',
  ttft: 'healthy',
  cache: 'warning',
  score: 52,
  error_rate_score: 40,
  ttft_score: 100,
  cache_score: 50,
  minimum_sample: 20,
}

function metrics(requestCount: number, cacheDenominator = 100): MonitorMetric {
  return {
    success_requests: requestCount ? requestCount - 1 : 0,
    error_requests: requestCount ? 1 : 0,
    request_count: requestCount,
    token_count: 100,
    rpm: 1.5,
    tpm: 10.2,
    error_rate: requestCount ? 1 / requestCount : 0,
    cache_rate: cacheDenominator > 0 ? 0.5 : 0,
    cache_rate_numerator: cacheDenominator > 0 ? cacheDenominator / 2 : 0,
    cache_rate_denominator: cacheDenominator,
    ttft: { sample_count: requestCount, p50_ms: 100, p95_ms: 300, avg_ms: 150 },
    duration: { sample_count: requestCount, p50_ms: 500, p95_ms: 900, avg_ms: 600 },
    upstream_affected_requests: 2,
    upstream_attempt_count: 3,
  }
}

describe('RelayPulseMatrix', () => {
  it('shows privacy-safe hover tooltips and multi-band colors without click modal', async () => {
    const wrapper = mount(RelayPulseMatrix, {
      props: {
        rows: [{
          platform: 'openai',
          group_id: 7,
          group_name: '默认组',
          model: 'gpt-5',
          metrics: metrics(10),
          health,
          buckets: [
            { bucket_start: '2026-08-01T00:00:00Z', metrics: metrics(10), health },
            { bucket_start: '2026-08-01T00:01:00Z', metrics: metrics(0), health },
          ],
        }],
        coverage: {
          requested_start: '2026-08-01T00:00:00Z',
          requested_end: '2026-08-01T00:03:00Z',
          coverage_start: '2026-08-01T00:00:00Z',
          data_through: '2026-08-01T00:03:00Z',
          computed_at: '2026-08-01T00:03:00Z',
          aggregation_lag_seconds: 0,
          coverage_complete: true,
          bucket_seconds: 60,
        },
        healthMode: 'overall',
      },
    })

    const cells = wrapper.findAll('.pulse-cell')
    expect(cells).toHaveLength(3)
    // Hover tooltip content (privacy-safe: no absolute request/error counts)
    await cells[0].trigger('mouseenter')
    expect(cells[0].attributes('title')).toBeUndefined()
    expect(wrapper.findAll('[role="tooltip"]')).toHaveLength(0)
    const tips = document.body.querySelectorAll('[role="tooltip"]')
    expect(tips).toHaveLength(1)
    const tip = tips[0].textContent ?? ''
    expect(tip).toContain('成功率')
    expect(tip).toContain('90.0%')
    expect(tip).toContain('首 Token')
    expect(tip).toContain('每秒 Token')
    expect(tip).toContain('缓存率')
    expect(tip).toContain('RPM')
    expect(tip).not.toContain('请求数')
    expect(tip).not.toContain('用户错误')
    expect(tip).not.toContain('上游受影响')
    // Summary columns: success · ttft · tokens/s · cache
    const header = wrapper.find('.matrix-header').text()
    expect(header).toContain('成功率')
    expect(header).toContain('延迟 P50')
    expect(header).toContain('每秒 Token')
    expect(header).toContain('缓存率')
    // Multi-band class from score 52 → score5
    expect(cells[0].classes().some((c) => c.startsWith('health-score'))).toBe(true)
    // Redacted user payloads may have request_count=0 but still include score.
    expect(cells[1].classes().some((c) => c.startsWith('health-score'))).toBe(true)
    expect(cells[2].classes()).toContain('health-unknown')

    await cells[0].trigger('mouseleave')
    expect(document.body.querySelector('[role="tooltip"]')).toBeNull()
    await cells[2].trigger('focus')
    expect(cells[2].attributes('title')).toBeUndefined()
    expect(cells[2].attributes('aria-label')).toContain('无流量')
    expect(document.body.querySelector('[role="tooltip"]')?.textContent).toContain('无流量')
    await cells[2].trigger('blur')
    expect(document.body.querySelector('[role="tooltip"]')).toBeNull()

    // Summary cells inherit the matrix glass surface. An opaque white block
    // here becomes a visible strip in the Apple theme, especially in dark mode.
    expect(wrapper.find('.dimension-cell').classes()).not.toContain('bg-white')
    expect(wrapper.find('.summary-value').classes()).not.toContain('bg-white')

    // No click-to-open modal
    await cells[0].trigger('click')
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })

  it('distinguishes observed success without a score from unknown data and scored failures', async () => {
    const unscored: MonitorHealth = {
      overall: 'unknown',
      error_rate: 'unknown',
      ttft: 'unknown',
      cache: 'unknown',
      minimum_sample: 50,
    }
    // The public endpoint can hide absolute counts and throughput even when a bucket has observations.
    const observed = { ...metrics(0, 0), rpm: 0, tpm: 0, success_rate: 1 }
    const ignoredFailure = { ...observed, success_rate: 0 }
    const wrapper = mount(RelayPulseMatrix, {
      props: {
        rows: [{
          platform: 'openai',
          metrics: ignoredFailure,
          health: unscored,
          buckets: [
            { bucket_start: '2026-08-01T00:00:00Z', metrics: observed, health: unscored },
            { bucket_start: '2026-08-01T00:01:00Z', metrics: ignoredFailure, health: unscored },
            { bucket_start: '2026-08-01T00:02:00Z', metrics: { ...observed, error_rate: 1 }, health: { ...health, score: 0 } },
          ],
        }],
        coverage: {
          requested_start: '2026-08-01T00:00:00Z',
          requested_end: '2026-08-01T00:04:00Z',
          coverage_start: '2026-08-01T00:00:00Z',
          data_through: '2026-08-01T00:04:00Z',
          computed_at: '2026-08-01T00:04:00Z',
          aggregation_lag_seconds: 0,
          coverage_complete: true,
          bucket_seconds: 60,
        },
        healthMode: 'overall',
        showThroughput: false,
      },
    })

    const cells = wrapper.findAll('.pulse-cell')
    expect(cells[0].classes()).toContain('health-observed')
    expect(cells[0].attributes('aria-label')).toContain('暂未评分')
    expect(cells[0].attributes('aria-label')).toContain('100.0%')
    expect(cells[0].attributes('aria-label')).not.toContain('RPM')
    expect(cells[1].classes()).toContain('health-unknown')
    expect(cells[1].attributes('aria-label')).toContain('成功率 0.00%')
    expect(cells[1].attributes('aria-label')).toContain('错误率 0.00%')
    expect(wrapper.find('.summary-value').text()).toBe('0.00%')
    expect(cells[2].classes()).toContain('health-score0')
    expect(cells[3].classes()).toContain('health-unknown')
    expect(cells[3].attributes('aria-label')).toContain('无流量')

    await wrapper.setProps({ healthMode: 'success' })
    expect(cells[0].classes()).toContain('health-observed')

    await wrapper.setProps({ healthMode: 'ttft' })
    expect(cells[0].classes()).toContain('health-unknown')
    expect(wrapper.text()).not.toContain('成功率 100%，暂未评分')
  })

  it('keeps the floating tooltip inside the viewport when the pointer is near the top-right edge', async () => {
    const wrapper = mount(RelayPulseMatrix, {
      props: {
        rows: [{ platform: 'openai', metrics: metrics(10), health, buckets: [] }],
        coverage: {
          requested_start: '2026-08-01T00:00:00Z',
          requested_end: '2026-08-01T00:01:00Z',
          coverage_start: '2026-08-01T00:00:00Z',
          data_through: '2026-08-01T00:01:00Z',
          computed_at: '2026-08-01T00:01:00Z',
          aggregation_lag_seconds: 0,
          coverage_complete: true,
          bucket_seconds: 60,
        },
        healthMode: 'overall',
      },
    })
    const original = HTMLElement.prototype.getBoundingClientRect
    const measure = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
      return this.role === 'tooltip' ? new DOMRect(0, 0, 184, 100) : original.call(this)
    })
    try {
      const cell = wrapper.find('.pulse-cell')
      await cell.trigger('mouseenter', { clientX: window.innerWidth - 5, clientY: 10 })
      await Promise.resolve()
      const tip = document.body.querySelector<HTMLElement>('[role="tooltip"]')!
      expect(Number.parseFloat(tip.style.left)).toBeLessThanOrEqual(window.innerWidth - 184)
      expect(Number.parseFloat(tip.style.top)).toBeGreaterThan(10)
      await cell.trigger('mousemove', { clientX: 5, clientY: 200 })
      expect(Number.parseFloat(tip.style.left)).toBeGreaterThanOrEqual(0)
      expect(Number.parseFloat(tip.style.top) + 100).toBeLessThan(200)
    } finally {
      measure.mockRestore()
    }
  })
})

describe('RelayPulseMatrix axis range', () => {
  it('uses selected requested range for the X axis even with partial coverage', () => {
    const wrapper = mount(RelayPulseMatrix, {
      props: {
        rows: [{
          platform: 'openai',
          group_id: 7,
          group_name: '默认组',
          model: 'gpt-5',
          metrics: metrics(10),
          health,
          buckets: [
            { bucket_start: '2026-08-01T00:02:00Z', metrics: metrics(10), health },
          ],
        }],
        coverage: {
          requested_start: '2026-08-01T00:00:00Z',
          requested_end: '2026-08-01T00:05:00Z',
          coverage_start: '2026-08-01T00:02:00Z',
          data_through: '2026-08-01T00:03:00Z',
          computed_at: '2026-08-01T00:03:00Z',
          aggregation_lag_seconds: 0,
          coverage_complete: false,
          bucket_seconds: 60,
        },
        healthMode: 'overall',
      },
    })
    // 5 minutes @ 60s buckets → 5 cells spanning the selected range
    expect(wrapper.findAll('.pulse-cell')).toHaveLength(5)
  })
})

describe('RelayPulseMatrix cache sampling', () => {
  it('shows an explicit unsampled state when a bucket and row have no cache samples', async () => {
    const unknownCacheHealth: MonitorHealth = {
      ...health,
      overall: 'healthy',
      cache: 'unknown',
      cache_score: null,
    }
    const wrapper = mount(RelayPulseMatrix, {
      props: {
        rows: [{
          platform: 'deepseek',
          model: 'deepseek-chat',
          metrics: metrics(1, 0),
          health: unknownCacheHealth,
          buckets: [{
            bucket_start: '2026-08-01T00:00:00Z',
            metrics: metrics(1, 0),
            health: unknownCacheHealth,
          }],
        }],
        coverage: {
          requested_start: '2026-08-01T00:00:00Z',
          requested_end: '2026-08-01T00:01:00Z',
          coverage_start: '2026-08-01T00:00:00Z',
          data_through: '2026-08-01T00:01:00Z',
          computed_at: '2026-08-01T00:01:00Z',
          aggregation_lag_seconds: 0,
          coverage_complete: true,
          bucket_seconds: 60,
        },
        healthMode: 'overall',
      },
    })

    const summaryValues = wrapper.findAll('.summary-value')
    expect(summaryValues.at(-1)?.text()).toBe('—')
    expect(wrapper.find('.pulse-cell').attributes('aria-label')).toContain('缓存率 —')

    await wrapper.setProps({ healthMode: 'cache' })
    expect(wrapper.find('.pulse-cell').classes()).toContain('health-unknown')
  })

  it('keeps displaying real cache rates when cache samples exist', () => {
    const wrapper = mount(RelayPulseMatrix, {
      props: {
        rows: [{
          platform: 'openai',
          model: 'gpt-5',
          metrics: metrics(10, 100),
          health,
          buckets: [{
            bucket_start: '2026-08-01T00:00:00Z',
            metrics: metrics(10, 100),
            health,
          }],
        }],
        coverage: {
          requested_start: '2026-08-01T00:00:00Z',
          requested_end: '2026-08-01T00:01:00Z',
          coverage_start: '2026-08-01T00:00:00Z',
          data_through: '2026-08-01T00:01:00Z',
          computed_at: '2026-08-01T00:01:00Z',
          aggregation_lag_seconds: 0,
          coverage_complete: true,
          bucket_seconds: 60,
        },
        healthMode: 'overall',
      },
    })

    expect(wrapper.findAll('.summary-value').at(-1)?.text()).toBe('50.0%')
    expect(wrapper.find('.pulse-cell').attributes('aria-label')).toContain('缓存率 50.0%')
  })
})
