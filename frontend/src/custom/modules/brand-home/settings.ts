import type { CustomSettingsPanel, CustomSettingsValues } from '../../registry'
import BrandHomeSettingsPanel from './admin/BrandHomeSettingsPanel.vue'

export const BRAND_HOMEPAGE_MODES = [
  'default',
  'pixel',
  'editorial',
  'portal',
  'gateway',
  'showcase',
  'dino',
  'random',
] as const

export type BrandHomepageMode = (typeof BRAND_HOMEPAGE_MODES)[number]

/** 随机模式参与轮换的候选首页（包含全部页面候选，排除 random 自身） */
export const RANDOM_HOMEPAGE_TARGETS = [
  '/home',
  '/Pixel',
  '/Editorial',
  '/Portal',
  '/Gateway',
  '/Showcase',
  '/Dino',
] as const

export interface BrandHomeSettings {
  default_homepage: BrandHomepageMode
}

export function normalizeBrandHomepage(value: unknown): BrandHomepageMode {
  if (typeof value !== 'string') return 'default'
  const normalized = value.trim().toLowerCase()
  return (BRAND_HOMEPAGE_MODES as readonly string[]).includes(normalized)
    ? (normalized as BrandHomepageMode)
    : 'default'
}

export function resolveHomepageRoute(mode: BrandHomepageMode, randomFn: () => number = Math.random): string {
  switch (mode) {
    case 'dino':
      return '/Dino'
    case 'pixel':
      return '/Pixel'
    case 'editorial':
      return '/Editorial'
    case 'portal':
      return '/Portal'
    case 'gateway':
      return '/Gateway'
    case 'showcase':
      return '/Showcase'
    case 'random': {
      const idx = Math.floor(Math.max(0, Math.min(0.999999, randomFn())) * RANDOM_HOMEPAGE_TARGETS.length)
      return RANDOM_HOMEPAGE_TARGETS[idx] ?? '/home'
    }
    case 'default':
    default:
      return '/home'
  }
}

const defaultBrandHomeSettings = (): BrandHomeSettings => ({
  default_homepage: 'default',
})

function readSettings(settings: CustomSettingsValues): BrandHomeSettings {
  const values = settings as Record<string, unknown>
  return {
    default_homepage: normalizeBrandHomepage(values.default_homepage),
  }
}

export const brandHomeSettingsPanels: readonly CustomSettingsPanel[] = [
  {
    id: 'brand-home',
    placement: 'site',
    order: 10,
    component: BrandHomeSettingsPanel,
    settingKeys: ['default_homepage'],
    createForm: defaultBrandHomeSettings,
    fromSettings: readSettings,
    toPayload: (form) => readSettings(form),
    validate: () => '',
  },
]
