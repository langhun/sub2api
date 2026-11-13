import { describe, expect, it } from 'vitest'
import { addRocketLoaderExclusion } from '../../../../../build/rocket-loader'

describe('Cloudflare Rocket Loader compatibility', () => {
  it('marks the generated module entry script as non-deferred', () => {
    const html = '<script type="module" crossorigin src="/assets/index-abc.js"></script>'

    expect(addRocketLoaderExclusion(html)).toBe(
      '<script data-cfasync="false" type="module" crossorigin src="/assets/index-abc.js"></script>'
    )
  })

  it('does not duplicate the exclusion marker', () => {
    const html = '<script data-cfasync="false" type="module" crossorigin src="/assets/index-abc.js"></script>'

    expect(addRocketLoaderExclusion(html)).toBe(html)
  })
})
