import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AuthLayout from '@/components/layout/AuthLayout.vue'

const appStore = vi.hoisted(() => ({
  siteName: 'DaiGua',
  siteLogo: '/custom/brand-identity/logo.svg',
  publicSettingsLoaded: true,
  cachedPublicSettings: {},
  fetchPublicSettings: vi.fn().mockResolvedValue(null),
}))

vi.mock('@/stores', () => ({ useAppStore: () => appStore }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

afterEach(() => {
  vi.useRealTimers()
  appStore.siteLogo = '/custom/brand-identity/logo.svg'
})

describe('shared auth footer', () => {
  it('lets visitors change appearance from the shared authentication layout', () => {
    const wrapper = mount(AuthLayout)
    expect(wrapper.get('button[aria-label="theme.toggle"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('登录和注册共用布局的年份从统一来源读取', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2030-02-01T00:00:00Z'))
    for (const content of ['登录', '创建账户']) {
      const wrapper = mount(AuthLayout, { slots: { default: content } })
      expect(wrapper.text()).toContain('© 2030 DaiGua. All rights reserved.')
      expect(wrapper.text()).not.toContain('Sub2API')
      wrapper.unmount()
    }
  })

  it('未配置或不安全的图标地址不会回退到上游旧标志', () => {
    for (const logo of ['', 'javascript:alert(1)']) {
      appStore.siteLogo = logo
      const wrapper = mount(AuthLayout)
      expect(wrapper.get('img').attributes('src')).toBe('/custom/brand-identity/logo.svg')
      wrapper.unmount()
    }
  })

  it('公开设置尚未加载时仍立即显示默认 Logo，避免刷新认证页出现空白', () => {
    appStore.publicSettingsLoaded = false
    appStore.siteLogo = '/custom/brand-identity/logo.svg'

    const wrapper = mount(AuthLayout)

    expect(wrapper.get('img').attributes('src')).toBe('/custom/brand-identity/logo.svg')
    expect(wrapper.text()).toContain('DaiGua')
    wrapper.unmount()
    appStore.publicSettingsLoaded = true
  })
})
