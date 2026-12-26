import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { RANDOM_HOMEPAGE_TARGETS, type BrandHomepageMode } from '../settings'

const { appStore, replace } = vi.hoisted(() => ({
  appStore: {
    publicSettingsLoaded: false,
    cachedPublicSettings: null as { default_homepage: BrandHomepageMode } | null,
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

describe('brand-home root redirect', () => {
  it.each([
    ['default', '/home'],
    ['dino', '/Dino'],
    ['pixel', '/Pixel'],
    ['editorial', '/Editorial'],
    ['portal', '/Portal'],
    ['gateway', '/Gateway'],
    ['showcase', '/Showcase'],
  ] as const)('loads %s default_homepage before redirecting to %s', async (defaultHomepage, target) => {
    appStore.publicSettingsLoaded = false
    appStore.cachedPublicSettings = null
    appStore.fetchPublicSettings.mockReset()
    appStore.fetchPublicSettings.mockImplementation(async () => {
      appStore.cachedPublicSettings = { default_homepage: defaultHomepage }
      appStore.publicSettingsLoaded = true
    })
    replace.mockReset()

    mount(RootHomeView)
    await flushPromises()

    expect(appStore.fetchPublicSettings).toHaveBeenCalledOnce()
    expect(replace).toHaveBeenCalledWith(target)
  })

  it('redirects random default_homepage to one of the candidate homepage routes', async () => {
    appStore.publicSettingsLoaded = true
    appStore.cachedPublicSettings = { default_homepage: 'random' }
    replace.mockReset()
    const randomSpy = vi.spyOn(Math, 'random').mockReturnValue(0.5)

    mount(RootHomeView)
    await flushPromises()

    expect(replace).toHaveBeenCalledOnce()
    expect(RANDOM_HOMEPAGE_TARGETS).toContain(replace.mock.calls[0]![0])
    randomSpy.mockRestore()
  })
})
