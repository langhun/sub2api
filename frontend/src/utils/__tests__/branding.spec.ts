import { beforeEach, describe, expect, it } from 'vitest'
import { updateFavicon } from '@/utils/branding'

describe('updateFavicon', () => {
  beforeEach(() => {
    document.head.innerHTML = '<link rel="icon" href="/logo.svg">'
  })

  it('replaces the default favicon with the configured logo', () => {
    updateFavicon('https://example.com/custom-logo.png')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.href).toBe('https://example.com/custom-logo.png')
  })

  it('ignores unsafe logo URLs', () => {
    updateFavicon('javascript:alert(1)')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.getAttribute('href')).toBe('/logo.svg')
  })

  it('keeps one favicon link when the shell already contains duplicate icon variants', () => {
    document.head.innerHTML = [
      '<link rel="icon" type="image/svg+xml" href="/logo.svg">',
      '<link rel="shortcut icon" href="/favicon.ico">',
    ].join('')

    updateFavicon('/custom/brand-identity/logo.svg?v=2')

    expect(document.querySelectorAll('link[rel="icon"]').length).toBe(1)
    expect(document.querySelector<HTMLLinkElement>('link[rel="icon"]')?.getAttribute('type')).toBe('image/svg+xml')
    expect(document.querySelector<HTMLLinkElement>('link[rel="icon"]')?.getAttribute('href')).toBe('/custom/brand-identity/logo.svg?v=2')
    expect(document.querySelector('link[rel="shortcut icon"]')).toBeNull()
  })
})
