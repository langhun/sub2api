import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { RANDOM_HOMEPAGE_TARGETS, type BrandHomepageMode } from '../settings'

const { appStore, replace } = vi.hoisted(() => ({
  appStore: {
    publicSettingsLoaded: true,
    cachedPublicSettings: { default_homepage: 'default' as BrandHomepageMode },
    fetchPublicSettings: vi.fn(),
  },
  replace: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ replace }),
}))

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
}))

import RootHomeView from '../RootHomeView.vue'
import { brandHomeRoutes } from '../routes'

describe('brand-home routes', () => {
  it('registers all brand homepage candidates and the root redirect route', () => {
    expect(brandHomeRoutes).toMatchObject([
      { path: '/Dino', name: 'DaiGua' },
      { path: '/Pixel', name: 'PixelHome' },
      { path: '/Editorial', name: 'EditorialHome' },
      { path: '/Portal', name: 'PortalHome' },
      { path: '/Gateway', name: 'GatewayHome' },
      { path: '/Showcase', name: 'ShowcaseHome' },
      { path: '/', name: 'RootHome' },
    ])
  })

  it.each([
    ['default', '/home'],
    ['dino', '/Dino'],
    ['pixel', '/Pixel'],
    ['editorial', '/Editorial'],
    ['portal', '/Portal'],
    ['gateway', '/Gateway'],
    ['showcase', '/Showcase'],
  ] as const)('redirects %s homepage mode to %s', async (defaultHomepage, target) => {
    appStore.publicSettingsLoaded = true
    appStore.cachedPublicSettings = { default_homepage: defaultHomepage }
    replace.mockReset()

    mount(RootHomeView)
    await flushPromises()

    expect(replace).toHaveBeenCalledWith(target)
  })

  it('redirects random mode to one of the candidate routes', async () => {
    appStore.publicSettingsLoaded = true
    appStore.cachedPublicSettings = { default_homepage: 'random' }
    replace.mockReset()

    mount(RootHomeView)
    await flushPromises()

    expect(RANDOM_HOMEPAGE_TARGETS).toContain(replace.mock.calls[0]![0])
  })

  it('falls back to the default page when public settings fail to load', async () => {
    appStore.publicSettingsLoaded = false
    appStore.cachedPublicSettings = null as any
    appStore.fetchPublicSettings.mockRejectedValueOnce(new Error('network failure'))
    replace.mockReset()

    mount(RootHomeView)
    await flushPromises()

    expect(replace).toHaveBeenCalledWith('/home')
  })
})
