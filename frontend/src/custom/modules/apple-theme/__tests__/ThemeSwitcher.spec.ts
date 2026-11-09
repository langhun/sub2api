import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import ThemeSwitcher from '../ThemeSwitcher.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => ({
      'theme.toggle': '切换主题',
      'theme.modeLabel': '明暗模式',
      'theme.modeLight': '浅色',
      'theme.modeDark': '深色',
      'theme.modeAuto': '跟随系统',
      'theme.modeTime': '按本地时间',
    })[key] ?? key,
  }),
}))

describe('ThemeSwitcher', () => {
  it('keeps the theme menu open after clicking the trigger', async () => {
    const wrapper = mount(ThemeSwitcher, {
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    await wrapper.get('button[aria-label="切换主题"]').trigger('click')

    expect(wrapper.find('.dropdown').exists()).toBe(true)
    expect(wrapper.get('button[aria-label="切换主题"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.get('button[aria-pressed="true"]').text()).toContain('按本地时间')
    expect(wrapper.text()).toContain('明暗模式')
    expect(wrapper.text()).not.toContain('Apple Glass')
  })

  it('keeps the mode menu usable on narrow mobile widths', async () => {
    const wrapper = mount(ThemeSwitcher, {
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    await wrapper.get('button[aria-label="切换主题"]').trigger('click')

    expect(wrapper.get('.dropdown').classes()).toContain('max-w-[calc(100vw-1rem)]')
    expect(wrapper.text()).toContain('按本地时间')
  })

  it('closes the menu with Escape', async () => {
    const wrapper = mount(ThemeSwitcher, {
      attachTo: document.body,
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    await wrapper.get('button[aria-label="切换主题"]').trigger('click')
    await wrapper.get('[role="group"]').trigger('keydown', { key: 'Escape' })

    expect(wrapper.get('button[aria-label="切换主题"]').attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(wrapper.get('button[aria-label="切换主题"]').element)

    await wrapper.get('button[aria-label="切换主题"]').trigger('click')
    await wrapper.get('button[aria-label="切换主题"]').trigger('keydown', { key: 'Escape' })
    expect(wrapper.get('button[aria-label="切换主题"]').attributes('aria-expanded')).toBe('false')
    wrapper.unmount()
  })
})
