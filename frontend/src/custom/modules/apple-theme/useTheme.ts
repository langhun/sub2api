import { computed, ref, watch } from 'vue'

export type ThemeMode = 'light' | 'dark' | 'auto' | 'time'
export type ThemeStyle = 'default' | 'apple'

type PublicThemeSettings = {
  enable_apple_theme?: boolean
  default_theme_mode?: ThemeMode
  theme_style?: 'glass' | 'classic'
}

const THEME_MODE_KEY = 'theme'
const THEME_MODE_VERSION_KEY = 'theme-mode-version'
const THEME_MODE_VERSION = '2'
const DAY_START_HOUR = 7
const NIGHT_START_HOUR = 19
const CLOCK_RECHECK_MS = 60_000
let unpersistedThemeMode: ThemeMode | null = null

function getSystemTheme(): 'light' | 'dark' {
  if (typeof window === 'undefined') return 'light'
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function getTimeBasedTheme(date: Date): 'light' | 'dark' {
  const hour = date.getHours()
  return hour >= DAY_START_HOUR && hour < NIGHT_START_HOUR ? 'light' : 'dark'
}

function readStoredMode(): ThemeMode | null {
  if (typeof window === 'undefined') return null
  if (unpersistedThemeMode !== null) return unpersistedThemeMode
  try {
    const storage = window.localStorage
    const stored = storage.getItem(THEME_MODE_KEY)
    if (stored !== 'light' && stored !== 'dark' && stored !== 'auto' && stored !== 'time') return null

    // `auto` was the old server default. Migrate only unversioned values so a
    // user who explicitly chooses auto after this release keeps that choice.
    if (stored === 'auto' && storage.getItem(THEME_MODE_VERSION_KEY) !== THEME_MODE_VERSION) {
      writeStoredMode('time')
      return 'time'
    }

    return stored
  } catch {
    return null
  }
}

function writeStoredMode(mode: ThemeMode): void {
  if (typeof window === 'undefined') return
  try {
    const storage = window.localStorage
    storage.setItem(THEME_MODE_VERSION_KEY, THEME_MODE_VERSION)
    storage.setItem(THEME_MODE_KEY, mode)
    unpersistedThemeMode = null
  } catch {
    unpersistedThemeMode = mode
  }
}

function readDefaultMode(settings?: PublicThemeSettings): ThemeMode {
  const mode = settings?.default_theme_mode
  return mode === 'light' || mode === 'dark' || mode === 'auto' || mode === 'time' ? mode : 'time'
}

function readThemeStyle(settings?: PublicThemeSettings): ThemeStyle {
  if (typeof settings?.enable_apple_theme === 'boolean') {
    return settings.enable_apple_theme ? 'apple' : 'default'
  }
  return settings?.theme_style === 'classic' ? 'default' : 'apple'
}

const injectedSettings = typeof window === 'undefined' ? undefined : window.__APP_CONFIG__
const themeMode = ref<ThemeMode>(readStoredMode() ?? readDefaultMode(injectedSettings))
const themeStyle = ref<ThemeStyle>(readThemeStyle(injectedSettings))
const systemTheme = ref<'light' | 'dark'>(getSystemTheme())
const timeTheme = ref(getTimeBasedTheme(new Date()))
let timeRefreshTimer: number | undefined

const effectiveMode = computed<'light' | 'dark'>(() => {
  if (themeMode.value === 'auto') return systemTheme.value
  if (themeMode.value === 'time') return timeTheme.value
  return themeMode.value
})

function applyTheme(): void {
  if (typeof document === 'undefined') return
  const html = document.documentElement
  html.classList.toggle('dark', effectiveMode.value === 'dark')
  html.setAttribute('data-theme', themeStyle.value)
  if (themeStyle.value === 'apple') html.setAttribute('data-glass', 'true')
  else html.removeAttribute('data-glass')
}

function syncTimeSchedule(): void {
  if (typeof window === 'undefined') return
  if (timeRefreshTimer !== undefined) {
    window.clearTimeout(timeRefreshTimer)
    timeRefreshTimer = undefined
  }
  if (themeMode.value !== 'time') return

  const now = new Date()
  timeTheme.value = getTimeBasedTheme(now)
  const nextChange = new Date(now)
  nextChange.setHours(timeTheme.value === 'light' ? NIGHT_START_HOUR : DAY_START_HOUR, 0, 0, 0)
  if (nextChange <= now) nextChange.setDate(nextChange.getDate() + 1)
  const untilBoundary = nextChange.getTime() - now.getTime()
  // A device clock or time zone can change without any browser event.
  const delay = document.hidden ? untilBoundary : Math.min(untilBoundary, CLOCK_RECHECK_MS)
  timeRefreshTimer = window.setTimeout(syncTimeSchedule, delay)
}

function updateThemeMode(mode: ThemeMode): void {
  themeMode.value = mode
  syncTimeSchedule()
}

watch([themeStyle, effectiveMode], applyTheme, { immediate: true })

if (typeof window !== 'undefined') {
  const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
  const onMediaChange = (event: MediaQueryListEvent) => {
    systemTheme.value = event.matches ? 'dark' : 'light'
    // Keep the document class synchronized immediately. The reactive watcher
    // is batched, while browser media-query events can arrive during module
    // replacement or other global theme updates.
    applyTheme()
  }
  if (typeof mediaQuery.addEventListener === 'function') mediaQuery.addEventListener('change', onMediaChange)
  else mediaQuery.addListener?.(onMediaChange)

  document.addEventListener('visibilitychange', syncTimeSchedule)
  window.addEventListener('focus', syncTimeSchedule)
  window.addEventListener('pageshow', syncTimeSchedule)
  syncTimeSchedule()
}

export function applyGlobalThemeSettings(settings: PublicThemeSettings): void {
  updateThemeMode(readStoredMode() ?? readDefaultMode(settings))
  themeStyle.value = readThemeStyle(settings)
  applyTheme()
}

function setThemeMode(mode: ThemeMode): void {
  updateThemeMode(mode)
  writeStoredMode(mode)
}

export function useTheme() {
  return {
    themeMode,
    themeStyle,
    effectiveMode,
    setThemeMode,
    toggleMode: () => {
      setThemeMode(effectiveMode.value === 'dark' ? 'light' : 'dark')
    },
  }
}
