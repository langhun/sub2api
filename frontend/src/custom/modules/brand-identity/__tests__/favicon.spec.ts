import { beforeEach, describe, expect, it } from 'vitest'
import { updateFavicon } from '../favicon'

describe('custom brand favicon', () => {
  beforeEach(() => {
    document.head.innerHTML = '<link rel="icon" type="image/svg+xml" href="/custom/brand-identity/logo.svg">'
  })

  it('does not rewrite an unchanged favicon during bootstrap and mount updates', () => {
    const link = document.querySelector('link')!
    const observer = new MutationObserver(() => {})
    observer.observe(document.head, { attributes: true, childList: true, subtree: true })
    observer.takeRecords()

    updateFavicon('/custom/brand-identity/logo.svg')
    updateFavicon(new URL('/custom/brand-identity/logo.svg', document.baseURI).href)

    expect(document.querySelector('link')).toBe(link)
    expect(observer.takeRecords()).toHaveLength(0)
    observer.disconnect()
  })
})
