export type ThemeMode = 'light' | 'dark' | 'auto' | 'time'
export type ThemeStyle = 'default' | 'apple'

export type PublicThemeSettings = {
  enable_apple_theme?: boolean
  default_theme_mode?: ThemeMode
  theme_style?: 'glass' | 'classic'
}

export function readDefaultMode(settings?: PublicThemeSettings): ThemeMode {
  const mode = settings?.default_theme_mode
  return mode === 'light' || mode === 'dark' || mode === 'auto' || mode === 'time' ? mode : 'time'
}

export function readThemeStyle(settings?: PublicThemeSettings): ThemeStyle {
  if (typeof settings?.enable_apple_theme === 'boolean') {
    return settings.enable_apple_theme ? 'apple' : 'default'
  }
  return settings?.theme_style === 'classic' ? 'default' : 'apple'
}
