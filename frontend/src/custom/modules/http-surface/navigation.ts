// Vue Router matches static segments case-insensitively and accepts trailing
// slashes. Normalize internal SPA navigation without touching query/hash or IDs.
export function canonicalNavigation(path: string, pattern: string): string | undefined {
  if (!pattern || pattern.includes('(') || /\\|\/\/|%2f|%5c/i.test(path)) return undefined
  const actual = path.replace(/\/+$/, '').split('/')
  const expected = pattern.replace(/\/+$/, '').split('/')
  if (actual.length !== expected.length) return undefined

  const parts: string[] = []
  for (let i = 0; i < expected.length; i++) {
    const segment = expected[i]
    if (segment.startsWith(':')) {
      if (!actual[i]) return undefined
      parts.push(actual[i])
    } else {
      if (segment.toLowerCase() !== actual[i].toLowerCase()) return undefined
      parts.push(segment.toLowerCase())
    }
  }
  const canonical = parts.join('/') || '/'
  return canonical !== path ? canonical : undefined
}
