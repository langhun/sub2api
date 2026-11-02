import { createMemoryHistory, createRouter } from 'vue-router'
import { describe, expect, it } from 'vitest'
import { canonicalNavigation } from '../navigation'

describe('canonical UI navigation', () => {
  it.each([
    ['/Login/', '/login', '/login'],
    ['/Dino', '/Dino', '/dino'],
    ['/LEGAL/TermsV2/', '/legal/:documentId', '/legal/TermsV2'],
    ['/docs/OpenAI/', '/docs/:topic', '/docs/OpenAI'],
  ])('normalizes %s while preserving dynamic parameters', async (path, pattern, want) => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: pattern, component: { template: '<div />' } }]
    })
    router.beforeEach(to => {
      const next = canonicalNavigation(to.path, to.matched[to.matched.length - 1]?.path ?? '')
      if (next) return { path: next, query: to.query, hash: to.hash, replace: true }
    })
    await router.push(`${path}?q=AbC#section`)
    expect(router.currentRoute.value.path).toBe(want)
    expect(router.currentRoute.value.query).toEqual({ q: 'AbC' })
    expect(router.currentRoute.value.hash).toBe('#section')
  })

  it.each([
    ['/login', '/login'],
    ['/v1/Models/', ''],
    ['/Assets/Logo.svg', ''],
    ['/Unknown/', '/:pathMatch(.*)*'],
    ['/docs/A%2FB/', '/docs/:topic'],
    ['//evil.example/login', '/login'],
  ])('keeps canonical, unknown, or sensitive path %s unchanged', (path, pattern) => {
    expect(canonicalNavigation(path, pattern)).toBeUndefined()
  })
})
