/** Site identity belongs to the Overlay; protocol and upstream attribution do not. */
export const defaultSiteName = 'DaiGua'
export const defaultSiteLogo = '/custom/brand-identity/logo.svg'

declare const __SITE_COPYRIGHT_YEAR__: number

export function resolveSiteName(value?: string): string {
  const name = value?.trim()
  return !name || /^sub2api$/i.test(name) ? defaultSiteName : name
}

export function resolveSiteLogo(value?: string): string {
  const logo = value?.trim()
  return !logo || logo === '/logo.svg' ? defaultSiteLogo : logo
}

export function normalizeSiteBranding<T extends { site_name?: string; site_logo?: string }>(settings: T): T {
  return {
    ...settings,
    site_name: resolveSiteName(settings.site_name),
    site_logo: resolveSiteLogo(settings.site_logo),
  }
}

export function formatSiteTitle(pageTitle: string | undefined, siteName?: string): string {
  const name = resolveSiteName(siteName)
  const title = pageTitle?.trim()
  return !title || title.localeCompare(name, undefined, { sensitivity: 'accent' }) === 0
    ? name
    : `${title} - ${name}`
}

/** One build-time year shared by every page, with a fallback for tests/tools. */
export function getCopyrightYear(): number {
  return typeof __SITE_COPYRIGHT_YEAR__ === 'number' ? __SITE_COPYRIGHT_YEAR__ : new Date().getFullYear()
}
