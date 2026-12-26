import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

const { localeRef, stores } = vi.hoisted(() => ({
  localeRef: { value: 'zh' },
  stores: {
    app: {
      siteName: 'DaiGua',
      siteLogo: '',
      docUrl: '/docs',
      cachedPublicSettings: {
        site_name: 'DaiGua',
        site_subtitle: '',
        doc_url: '/docs',
        model_plaza_enabled: true,
        model_plaza_require_auth: false,
      },
    },
    auth: { isAuthenticated: false, isAdmin: false },
  },
}))

const reactiveLocale = ref('zh')
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key, locale: reactiveLocale }),
  createI18n: () => ({ global: { locale: localeRef } }),
}))
vi.mock('@/stores', () => ({
  useAppStore: () => stores.app,
  useAuthStore: () => stores.auth,
}))

import EditorialHomeView from '../EditorialHomeView.vue'
import PortalHomeView from '../PortalHomeView.vue'
import GatewayHomeView from '../GatewayHomeView.vue'
import ShowcaseHomeView from '../ShowcaseHomeView.vue'
import PixelHomeView from '../PixelHomeView.vue'
import DaiGuaView from '../DaiGuaView.vue'

describe('brand-home bilingual (zh / en) copy switching', () => {
  beforeEach(() => {
    localeRef.value = 'zh'
    reactiveLocale.value = 'zh'
  })

  it.each([
    ['PixelHomeView', PixelHomeView, '一个 API', 'One API to Unify Every AI Model'],
    ['EditorialHomeView', EditorialHomeView, '一套密钥，接入你常用的全部客户端', 'One key for every client in your daily stack'],
    ['PortalHomeView', PortalHomeView, '一个门户，统一治理全部智能模型接入', 'One portal for smart-tool access management'],
    ['GatewayHomeView', GatewayHomeView, '让每一个想法', 'Turn every idea'],
    ['ShowcaseHomeView', ShowcaseHomeView, '一个 Key', 'One Key.'],
    ['DaiGuaView', DaiGuaView, '登录', 'Sign In'],
  ] as const)('%s renders Chinese in zh and pure English in en without stray Chinese text', async (_name, Component, zhSnippet, enSnippet) => {
    reactiveLocale.value = 'zh'
    const wrapper = mount(Component, {
      global: {
        stubs: {
          RouterLink: { template: '<a><slot /></a>' },
          LocaleSwitcher: { template: '<div />' },
          ThemeSwitcher: { template: '<div />' },
          ChromiumDinoRunner: { template: '<div />' },
        },
      },
    })

    expect(wrapper.text()).toContain(zhSnippet)

    reactiveLocale.value = 'en'
    await wrapper.vm.$nextTick()

    const enText = wrapper.text()
    expect(enText).toContain(enSnippet)
    expect(enText).not.toMatch(/[\u4e00-\u9fff]/)

    wrapper.unmount()
  })
})
