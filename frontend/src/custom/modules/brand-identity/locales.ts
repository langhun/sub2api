import { defaultSiteName } from './identity'

type LocaleTree = Record<string, unknown>

/**
 * Brand UI copy at the existing locale mount. References to upstream sites and
 * the Sub2API plugin host describe a technology, rather than this site's name.
 */
export function brandLocale<T extends LocaleTree>(messages: T, prefix = ''): T {
  return Object.fromEntries(Object.entries(messages).map(([key, value]) => {
    const path = prefix ? `${prefix}.${key}` : key
    if (/^(admin\.plugins|adminCompliance)(\.|$)/.test(path) || /upstreamBilling/i.test(path)) {
      return [key, value]
    }
    if (typeof value === 'string') {
      return [key, value.replace(/\bSub2API\b/g, defaultSiteName)]
    }
    if (value && typeof value === 'object' && !Array.isArray(value)) {
      return [key, brandLocale(value as LocaleTree, path)]
    }
    return [key, value]
  })) as T
}
