import { describe, expect, it } from 'vitest'

import {
  brandHomeSettingsPanels,
  BRAND_HOMEPAGE_MODES,
  RANDOM_HOMEPAGE_TARGETS,
  resolveHomepageRoute,
} from '../settings'

describe('brand-home settings', () => {
  const panel = brandHomeSettingsPanels[0]!

  it('defaults the homepage independently from theme settings', () => {
    expect(panel.createForm()).toEqual({
      default_homepage: 'default',
    })
  })

  it.each(BRAND_HOMEPAGE_MODES)('round-trips supported homepage value %s without owning theme keys', (mode) => {
    expect(panel.settingKeys).not.toContain('theme_style')
    expect(panel.toPayload({ default_homepage: mode })).toEqual({
      default_homepage: mode,
    })
  })

  it('falls back to the default homepage for unsupported values', () => {
    expect(panel.fromSettings({ default_homepage: 'invalid', theme_style: 'invalid' })).toEqual({
      default_homepage: 'default',
    })
  })

  it('selects across all candidate routes when random mode is configured', () => {
    expect(resolveHomepageRoute('random', () => 0)).toBe(RANDOM_HOMEPAGE_TARGETS[0])
    expect(resolveHomepageRoute('random', () => 0.99)).toBe(RANDOM_HOMEPAGE_TARGETS.at(-1))
  })
})
