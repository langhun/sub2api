import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import { applyGlobalThemeSettings, getTimeBasedTheme, useTheme } from '../useTheme'

describe('useTheme', () => {
  beforeEach(() => {
    localStorage.clear()
    document.documentElement.className = ''
    document.documentElement.removeAttribute('data-glass')
    document.documentElement.removeAttribute('data-theme')
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('uses server settings for the global theme style and ignores local overrides', () => {
    localStorage.setItem('theme-style', 'default')

    applyGlobalThemeSettings({ enable_apple_theme: true, default_theme_mode: 'auto' })
    expect(useTheme().themeStyle.value).toBe('apple')
    expect(document.documentElement.dataset.glass).toBe('true')

    applyGlobalThemeSettings({ enable_apple_theme: false, default_theme_mode: 'auto' })
    expect(useTheme().themeStyle.value).toBe('default')
    expect(document.documentElement.hasAttribute('data-glass')).toBe(false)
  })

  it('supports the legacy server theme_style without writing a style preference', () => {
    localStorage.removeItem('theme-style')

    applyGlobalThemeSettings({ theme_style: 'classic' })

    expect(useTheme().themeStyle.value).toBe('default')
    expect(localStorage.getItem('theme-style')).toBeNull()
  })

  it('uses the server default mode until the user chooses a local mode', () => {
    applyGlobalThemeSettings({ enable_apple_theme: true, default_theme_mode: 'dark' })
    expect(useTheme().effectiveMode.value).toBe('dark')

    useTheme().setThemeMode('light')
    applyGlobalThemeSettings({ enable_apple_theme: true, default_theme_mode: 'dark' })

    expect(useTheme().effectiveMode.value).toBe('light')
    expect(localStorage.getItem('theme')).toBe('light')
  })

  it('uses the browser local time for time mode', () => {
    expect(getTimeBasedTheme(new Date(2026, 8, 5, 6, 59))).toBe('dark')
    expect(getTimeBasedTheme(new Date(2026, 8, 5, 7, 0))).toBe('light')
    expect(getTimeBasedTheme(new Date(2026, 8, 5, 18, 59))).toBe('light')
    expect(getTimeBasedTheme(new Date(2026, 8, 5, 19, 0))).toBe('dark')
  })

  it('falls back to local-time mode when the server omits a default', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 8, 5, 20, 0))

    applyGlobalThemeSettings({ enable_apple_theme: true })

    expect(useTheme().themeMode.value).toBe('time')
    expect(useTheme().effectiveMode.value).toBe('dark')
  })

  it('accepts the time-based server default', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 8, 5, 20, 0))

    applyGlobalThemeSettings({ enable_apple_theme: true, default_theme_mode: 'time' })
    expect(useTheme().themeMode.value).toBe('time')
    expect(useTheme().effectiveMode.value).toBe('dark')
    expect(document.documentElement.classList.contains('dark')).toBe(true)

    useTheme().setThemeMode('time')
    expect(localStorage.getItem('theme')).toBe('time')
  })

  it('switches at dusk and the next morning after the user enables local-time mode', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 8, 5, 18, 59, 59))
    applyGlobalThemeSettings({ default_theme_mode: 'light' })
    const theme = useTheme()

    theme.setThemeMode('time')
    expect(theme.effectiveMode.value).toBe('light')

    await vi.advanceTimersByTimeAsync(1_000)
    expect(theme.effectiveMode.value).toBe('dark')
    expect(document.documentElement.classList.contains('dark')).toBe(true)

    await vi.advanceTimersByTimeAsync(new Date(2026, 8, 6, 7).getTime() - Date.now())
    expect(theme.effectiveMode.value).toBe('light')
    expect(document.documentElement.classList.contains('dark')).toBe(false)
    expect(localStorage.getItem('theme')).toBe('time')
  })

  it.each(['focus', 'pageshow', 'visibilitychange'])(
    'corrects the theme and re-arms the next boundary on %s after the clock moves',
    async (event) => {
      vi.useFakeTimers()
      vi.setSystemTime(new Date(2026, 8, 5, 10))
      const theme = useTheme()
      theme.setThemeMode('time')
      expect(theme.effectiveMode.value).toBe('light')

      // Changing the system time does not make the existing timeout fire.
      vi.setSystemTime(new Date(2026, 8, 6, 6, 59, 59))
      if (event === 'visibilitychange') {
        document.dispatchEvent(new Event(event))
      } else {
        window.dispatchEvent(new Event(event))
      }
      await nextTick()
      expect(theme.effectiveMode.value).toBe('dark')
      expect(document.documentElement.classList.contains('dark')).toBe(true)

      await vi.advanceTimersByTimeAsync(1_000)
      expect(theme.effectiveMode.value).toBe('light')
      expect(document.documentElement.classList.contains('dark')).toBe(false)
    },
  )

  it('corrects a foreground clock change without waiting for focus or visibility events', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 8, 5, 10))
    const theme = useTheme()
    theme.setThemeMode('time')
    expect(theme.effectiveMode.value).toBe('light')

    vi.setSystemTime(new Date(2026, 8, 5, 20))
    await vi.advanceTimersByTimeAsync(60_000)

    expect(theme.effectiveMode.value).toBe('dark')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })

  it('migrates an unversioned legacy auto preference to local-time mode', () => {
    localStorage.setItem('theme', 'auto')

    applyGlobalThemeSettings({ enable_apple_theme: true, default_theme_mode: 'time' })

    expect(localStorage.getItem('theme')).toBe('time')
    expect(localStorage.getItem('theme-mode-version')).toBe('2')
  })

  it('reacts to system color changes in auto mode without overriding an explicit mode', async () => {
    vi.useFakeTimers()
    let onChange: ((event: MediaQueryListEvent) => void) | undefined
    vi.stubGlobal('matchMedia', vi.fn(() => ({
      matches: false,
      addEventListener: (_type: string, handler: (event: MediaQueryListEvent) => void) => {
        onChange = handler
      },
    })))
    vi.resetModules()
    try {
      const module = await import('../useTheme')
      module.applyGlobalThemeSettings({ enable_apple_theme: true, default_theme_mode: 'auto' })
      const theme = module.useTheme()
      expect(theme.effectiveMode.value).toBe('light')

      onChange?.({ matches: true } as MediaQueryListEvent)
      await nextTick()
      expect(theme.effectiveMode.value).toBe('dark')
      expect(document.documentElement.classList.contains('dark')).toBe(true)
      expect(document.documentElement.dataset.theme).toBe('apple')
      expect(document.documentElement.dataset.glass).toBe('true')

      onChange?.({ matches: false } as MediaQueryListEvent)
      await nextTick()
      expect(theme.effectiveMode.value).toBe('light')
      expect(document.documentElement.classList.contains('dark')).toBe(false)

      theme.setThemeMode('light')
      onChange?.({ matches: true } as MediaQueryListEvent)
      await nextTick()
      expect(theme.effectiveMode.value).toBe('light')
      expect(document.documentElement.classList.contains('dark')).toBe(false)

      theme.setThemeMode('auto')
      await nextTick()
      expect(theme.effectiveMode.value).toBe('dark')
      expect(document.documentElement.classList.contains('dark')).toBe(true)
    } finally {
      vi.clearAllTimers()
      vi.unstubAllGlobals()
      localStorage.clear()
      document.documentElement.className = ''
      document.documentElement.removeAttribute('data-theme')
      document.documentElement.removeAttribute('data-glass')
    }
  })

  it('starts and keeps the selected mode for the session when storage is blocked', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 8, 5, 20))
    const storage = vi.spyOn(window, 'localStorage', 'get').mockImplementation(() => {
      throw new DOMException('Storage is blocked', 'SecurityError')
    })
    vi.resetModules()
    try {
      const module = await import('../useTheme')
      const theme = module.useTheme()

      expect(theme.effectiveMode.value).toBe('dark')
      theme.setThemeMode('light')
      module.applyGlobalThemeSettings({ default_theme_mode: 'dark' })
      expect(theme.effectiveMode.value).toBe('light')
      expect(document.documentElement.classList.contains('dark')).toBe(false)
    } finally {
      storage.mockRestore()
    }
  })
})
