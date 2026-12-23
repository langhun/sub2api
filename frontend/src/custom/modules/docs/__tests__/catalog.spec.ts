import { describe, expect, it } from 'vitest'

import { baselineTopicSlugs, docsCatalog, resolveDocsAsset } from '../catalog'

describe('documentation catalog', () => {
  it('keeps all established slugs and includes batch images', () => {
    const slugs = docsCatalog.map((entry) => entry.slug)
    expect(baselineTopicSlugs).toHaveLength(14)
    expect(slugs).toEqual(expect.arrayContaining([
      ...baselineTopicSlugs,
      'grok', 'grok-cli', 'sillytavern', 'tavernai', 'models', 'troubleshooting', 'security', 'batch-images',
    ]))
    expect(new Set(slugs).size).toBe(slugs.length)
    expect(new Set(docsCatalog.map((entry) => entry.order)).size).toBe(docsCatalog.length)

    for (const entry of docsCatalog) {
      expect(entry.updatedAt).toMatch(/^\d{4}-\d{2}-\d{2}$/)
      expect(entry.clientVersion).not.toHaveLength(0)
      expect(entry.sources.length).toBeGreaterThan(0)
      expect(entry.sources.every(({ verifiedAt }) => !verifiedAt || /^\d{4}-\d{2}-\d{2}$/.test(verifiedAt))).toBe(true)
      expect(entry.sources.every(({ kind, url }) => kind === 'implementation' || url?.startsWith('https://'))).toBe(true)
      expect(entry.related.every((slug) => slugs.includes(slug))).toBe(true)
      for (const body of Object.values(entry.body)) {
        expect(body).toContain('<!-- beginner -->')
        expect(body).toContain('<!-- reference -->')
      }
    }
  })

  it('registers real screenshots with provenance and bilingual captions', () => {
    for (const slug of ['quick-start', 'api-keys', 'billing', 'batch-images']) {
      const entry = docsCatalog.find((item) => item.slug === slug)!
      expect(entry.screenshots).toHaveLength(1)
      const [screenshot] = entry.screenshots
      expect(screenshot).toMatchObject({ slug, capture: 'real-client', client: 'DaiGua' })
      expect(resolveDocsAsset(screenshot.asset)).toBeTruthy()
      expect(screenshot.capturedAt).toMatch(/^\d{4}-\d{2}-\d{2}$/)
      expect(screenshot.version).toBeTruthy()
      for (const language of ['zh', 'en'] as const) {
        expect(screenshot.alt[language]).toBeTruthy()
        expect(screenshot.caption[language]).toBeTruthy()
        expect(entry.body[language]).toContain('asset:' + screenshot.asset)
      }
    }
    expect(resolveDocsAsset('grok/grok-cli-config.png')).toBe('')
  })


  it('keeps a versioned local capture for each of the ten tested clients', () => {
    const captures = docsCatalog.flatMap((article) => article.screenshots)
      .filter((screenshot) => screenshot.asset.startsWith('verified-clients/'))
    expect(new Set(captures.map((screenshot) => screenshot.client))).toEqual(new Set([
      'Grok Build CLI', 'Codex CLI', 'Claude Code', 'OpenCode', 'OpenClaw',
      'Hermes Agent', 'Gemini CLI', 'SillyTavern', 'TavernAI 2', 'New API',
    ]))
    for (const screenshot of captures) {
      expect(screenshot.capture).toBe('real-client')
      expect(screenshot.version).toBeTruthy()
      expect(resolveDocsAsset(screenshot.asset)).toBeTruthy()
    }
  })

  it('keeps official links for client setup in both languages', () => {
    const article = docsCatalog.find((entry) => entry.slug === 'grok-cli')!
    for (const body of Object.values(article.body)) {
      for (const url of ['https://docs.x.ai/build/settings', 'https://developers.openai.com/codex/config-reference',
        'https://opencode.ai/docs/providers/', 'https://docs.openclaw.ai/concepts/model-providers',
        'https://hermesagent.com/docs/zh-Hans/integrations/providers',
        'https://www.workbuddy.cn/docs/', 'https://zcode.z.ai/cn/docs/configuration#custom-provider']) {
        expect(body).toContain(url)
      }
      expect(body).toContain('X-Request-ID')
    }
  })
})
