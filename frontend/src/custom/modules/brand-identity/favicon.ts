import { sanitizeUrl } from '@/utils/url'

/** Update the browser icon without reloading an unchanged resource. */
export function updateFavicon(logoUrl: string): void {
  const sanitizedLogoUrl = sanitizeUrl(logoUrl, {
    allowRelative: true,
    allowDataUrl: true,
  })
  if (!sanitizedLogoUrl) return

  const existingLinks = Array.from(
    document.querySelectorAll<HTMLLinkElement>('link[rel="icon"], link[rel="shortcut icon"]'),
  )
  let link = existingLinks[0]
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    document.head.appendChild(link)
  }
  for (const duplicate of existingLinks.slice(1)) duplicate.remove()

  const targetHref = sanitizedLogoUrl.startsWith('data:')
    ? sanitizedLogoUrl
    : new URL(sanitizedLogoUrl, document.baseURI).href
  if (link.href === targetHref) return

  const dataMime = sanitizedLogoUrl.match(/^data:(image\/[a-z0-9.+-]+)/i)?.[1]?.toLowerCase()
  const pathname = sanitizedLogoUrl.startsWith('data:')
    ? ''
    : new URL(sanitizedLogoUrl, document.baseURI).pathname.toLowerCase()
  const extensionMime: Record<string, string> = {
    '.gif': 'image/gif',
    '.ico': 'image/x-icon',
    '.jpeg': 'image/jpeg',
    '.jpg': 'image/jpeg',
    '.png': 'image/png',
    '.svg': 'image/svg+xml',
    '.webp': 'image/webp',
  }
  const extension = pathname.slice(pathname.lastIndexOf('.'))
  const targetType = dataMime || extensionMime[extension] || 'image/x-icon'
  if (link.rel !== 'icon') link.rel = 'icon'
  if (link.type !== targetType) link.type = targetType
  if (link.href !== targetHref) link.href = sanitizedLogoUrl
}
