import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defaultSiteLogo } from '@/custom/branding'

const stores = vi.hoisted(() => ({
  app: { siteName: 'DaiGua', siteLogo: '' },
  auth: { isAuthenticated: false, isAdmin: false },
}))

vi.mock('@/stores', () => ({
  useAppStore: () => stores.app,
  useAuthStore: () => stores.auth,
}))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'zh' } }),
  createI18n: () => ({ global: { locale: { value: 'zh' } } }),
}))

import PixelHomeView from '../PixelHomeView.vue'

beforeEach(() => {
  stores.app.siteName = 'DaiGua'
  stores.app.siteLogo = ''
  stores.auth.isAuthenticated = false
  stores.auth.isAdmin = false
})

afterEach(() => {
  vi.useRealTimers()
})

describe('PixelHomeView', () => {
  it.each([
    ['', defaultSiteLogo],
    ['https://example.com/custom.svg', 'https://example.com/custom.svg'],
    ['javascript:alert(1)', defaultSiteLogo],
  ])('shares the site logo with the other layouts (%s)', (setting, expected) => {
    stores.app.siteLogo = setting
    const wrapper = mount(PixelHomeView)
    expect(wrapper.get('.av-brand img').attributes('src')).toBe(expected)
    wrapper.unmount()
  })

  it('页脚随统一当前年份更新，不固化发布年份', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2030-02-01T00:00:00Z'))
    const wrapper = mount(PixelHomeView)
    expect(wrapper.get('.av-footer').text()).toContain('© 2030 DaiGua')
    wrapper.unmount()
  })

  it('keeps the supplied visual style while rendering only local branding and routes', () => {
    const wrapper = mount(PixelHomeView)

    expect(wrapper.text()).toContain('DaiGua')
    expect(wrapper.text()).not.toMatch(/Aivoza|Wei-Shaw|GitHub/i)
    expect(wrapper.html()).not.toMatch(/aivoza\.com|github\.com/i)
    expect(wrapper.get('.av-code').text()).toContain(`${window.location.origin}/v1/chat/completions`)
    expect(wrapper.get('a[href="/docs"]').text()).toBe('开发文档')
    expect(wrapper.get('a[href="/login"]').text()).toContain('进入控制台')
  })

  it('does not expose the upstream default name when public settings are unavailable', () => {
    stores.app.siteName = 'Sub2API'

    const wrapper = mount(PixelHomeView)

    expect(wrapper.text()).toContain('DaiGua')
    expect(wrapper.text()).not.toContain('Sub2API')
    expect(wrapper.text()).toContain('/v1/chat/completions')
  })

  it('sends authenticated members to their applicable console', () => {
    stores.auth.isAuthenticated = true
    stores.auth.isAdmin = true

    const wrapper = mount(PixelHomeView)

    expect(wrapper.get('a[href="/admin/dashboard"]').text()).toContain('进入控制台')
  })
})
