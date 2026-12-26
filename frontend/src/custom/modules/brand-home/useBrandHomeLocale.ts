import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

/**
 * Returns a reactive helper picking Chinese vs English copy based on the
 * active vue-i18n locale (`zh*` -> zh, otherwise en).
 */
export function useBrandHomeLocale() {
  const { locale } = useI18n()
  const isZh = computed(() => String(locale?.value ?? 'zh').toLowerCase().startsWith('zh'))
  const bi = (zh: string, en: string): string => (isZh.value ? zh : en)
  return { isZh, bi }
}
