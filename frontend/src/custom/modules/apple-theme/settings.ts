import { readDefaultMode, readThemeStyle, type PublicThemeSettings, type ThemeMode } from './preferences'
import type { CustomSettingsPanel, CustomSettingsValues } from '../../registry'
import AppleThemeSettingsPanel from './admin/AppleThemeSettingsPanel.vue'

interface AppleThemeSettings {
  enable_apple_theme: boolean
  default_theme_mode: ThemeMode
}

const defaultAppleThemeSettings = (): AppleThemeSettings => ({
  enable_apple_theme: true,
  default_theme_mode: 'time',
})

function readSettings(settings: CustomSettingsValues): AppleThemeSettings {
  const values = settings as PublicThemeSettings
  return {
    enable_apple_theme: readThemeStyle(values) === 'apple',
    default_theme_mode: readDefaultMode(values),
  }
}

export const appleThemeSettingsPanels: readonly CustomSettingsPanel[] = [
  {
    id: 'apple-theme',
    placement: 'site',
    order: 15,
    component: AppleThemeSettingsPanel,
    settingKeys: ['enable_apple_theme', 'default_theme_mode'],
    createForm: defaultAppleThemeSettings,
    fromSettings: readSettings,
    toPayload: (form) => readSettings(form),
    validate: () => '',
  },
]
