import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import { applyGlobalThemeSettings, useTheme } from '@/custom/modules/apple-theme/useTheme'
import TokenUsageTrend from '../TokenUsageTrend.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('vue-chartjs', () => ({
  Line: { name: 'Line', props: ['data', 'options'], template: '<div />' },
}))

describe('TokenUsageTrend theme binding', () => {
  it('refreshes dataset and tooltip colors when the site changes style in the same mode', async () => {
    const style = document.createElement('style')
    style.textContent = `
      html[data-theme="apple"] { --ui-primary: #0071e3; --ui-text: #1d1d1f; }
      html[data-theme="default"] { --ui-primary: #2563eb; --ui-text: #1f2937; }
    `
    document.head.append(style)
    applyGlobalThemeSettings({ enable_apple_theme: true, default_theme_mode: 'light' })
    const wrapper = mount(TokenUsageTrend, {
      props: {
        trendData: [{
          date: '2026-05-08',
          requests: 1,
          input_tokens: 500,
          output_tokens: 100,
          cache_creation_tokens: 0,
          cache_read_tokens: 0,
          cost: 0.01,
          actual_cost: 0.005,
        }],
      },
    })
    try {
      const chart = wrapper.getComponent({ name: 'Line' })
      expect(chart.props('data').datasets[0].borderColor).toBe('#0071e3')
      expect(chart.props('options').plugins.tooltip.titleColor).toBe('#1d1d1f')

      applyGlobalThemeSettings({ enable_apple_theme: false, default_theme_mode: 'light' })
      await nextTick()

      expect(useTheme().effectiveMode.value).toBe('light')
      expect(chart.props('data').datasets[0].borderColor).toBe('#2563eb')
      expect(chart.props('options').plugins.tooltip.titleColor).toBe('#1f2937')
    } finally {
      wrapper.unmount()
      style.remove()
    }
  })
})
