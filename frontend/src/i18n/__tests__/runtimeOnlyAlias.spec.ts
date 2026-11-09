import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

describe('CSP-safe vue-i18n configuration', () => {
  it('pins Vite and Vitest to the runtime-only vue-i18n build', () => {
    const directory = dirname(fileURLToPath(import.meta.url))
    const viteConfig = readFileSync(resolve(directory, '../../../vite.config.ts'), 'utf8')
    const vitestConfig = readFileSync(resolve(directory, '../../../vitest.config.ts'), 'utf8')
    const alias = 'vue-i18n/dist/vue-i18n.runtime.esm-bundler.js'

    expect(viteConfig).toContain(alias)
    expect(vitestConfig).toContain(alias)
  })
})
