import { shallowRef, watch } from 'vue'
import { useTheme } from '@/custom/modules/apple-theme/useTheme'

type ReadToken = (name: string, fallback: string) => string

export function useChartTokenPalette<T>(buildPalette: (dark: boolean, read: ReadToken) => T) {
  const { effectiveMode, themeStyle } = useTheme()

  const readPalette = (mode: 'light' | 'dark') => {
    const root = typeof document === 'undefined' ? null : getComputedStyle(document.documentElement)
    return buildPalette(mode === 'dark', (name, fallback) => root?.getPropertyValue(name).trim() || fallback)
  }

  const palette = shallowRef<T>(readPalette(effectiveMode.value))
  watch([effectiveMode, themeStyle], ([mode]) => {
    palette.value = readPalette(mode)
  }, { flush: 'post' }) // Read after the document's theme attributes have updated.

  return palette
}
