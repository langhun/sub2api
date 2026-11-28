import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import { normalizeSiteBranding, resolveSiteLogo } from '../identity'
import { siteIdentityPlugin } from '../vite.mjs'
import { brandLocale } from '../locales'
import en from '@/i18n/locales/en'
import zh from '@/i18n/locales/zh'

describe('site identity', () => {
  it('源 HTML 默认 favicon 使用本站 Logo，而不是上游旧 Logo', () => {
    const html = readFileSync(resolve(process.cwd(), 'index.html'), 'utf8')
    expect(html).toContain('href="/custom/brand-identity/logo.svg"')
    expect(html).not.toContain('href="/logo.svg"')
  })

  it('品牌规范化保留管理员设置和无关公开字段', () => {
    const original = { site_name: ' Custom Site ', site_logo: 'https://example.com/brand.png', registration_enabled: false }
    expect(normalizeSiteBranding(original)).toEqual({
      site_name: 'Custom Site',
      site_logo: 'https://example.com/brand.png',
      registration_enabled: false,
    })
    expect(original.site_name).toBe(' Custom Site ')
    expect(resolveSiteLogo('/logo.svg')).toBe('/custom/brand-identity/logo.svg')
  })

  it('未连接配置服务时生成的 HTML 首屏也只展示本站品牌', () => {
    const plugin = siteIdentityPlugin()
    const hook = plugin.transformIndexHtml as { handler: (html: string) => string }
    const html = hook.handler('<html><head><title>Sub2API - AI API Gateway</title><link rel="icon" href="/logo.svg"></head><body><div id="app"></div></body></html>')
    const parsed = new DOMParser().parseFromString(html, 'text/html')
    expect(parsed.title).toBe('DaiGua - AI API Gateway')
    expect(parsed.querySelector('link[rel="icon"]')?.getAttribute('href')).toBe('/custom/brand-identity/logo.svg')
    expect(parsed.getElementById('app')).not.toBeNull()
    expect(html).not.toContain('Sub2API')
  })

  it('开发服务器将旧 Logo 地址重定向到 DaiGua Logo，并保留查询参数', () => {
    const plugin = siteIdentityPlugin()
    const configureServer = Reflect.get(plugin, 'configureServer') as (server: {
      middlewares: { use: (handler: (req: { url?: string }, res: {
        statusCode: number
        setHeader: (name: string, value: string) => void
        end: () => void
      }, next: () => void) => void) => void }
    }) => void
    let middleware: ((req: { url?: string }, res: {
      statusCode: number
      setHeader: (name: string, value: string) => void
      end: () => void
    }, next: () => void) => void) | undefined
    configureServer({
      middlewares: {
        use: (handler) => { middleware = handler },
      },
    })

    for (const [url, location] of [
      ['/logo.svg?v=old', '/custom/brand-identity/logo.svg?v=old'],
      ['/favicon.ico', '/custom/brand-identity/logo.svg'],
    ]) {
      const response = {
        statusCode: 0,
        headers: new Map<string, string>(),
        setHeader(name: string, value: string) { this.headers.set(name, value) },
        end() {},
      }
      let passedThrough = false
      middleware?.({ url }, response, () => { passedThrough = true })

      expect(passedThrough).toBe(false)
      expect(response.statusCode).toBe(302)
      expect(response.headers.get('Location')).toBe(location)
      expect(response.headers.get('Cache-Control')).toBe('no-store')
    }
  })

  it('品牌文案覆盖中文与英文安装向导和新用户引导', () => {
    const brandedZh = brandLocale(zh)
    const brandedEn = brandLocale(en)
    expect(brandedZh.setup.title).toBe('DaiGua 安装向导')
    expect(brandedEn.setup.title).toBe('DaiGua Setup')
    expect(JSON.stringify(brandedZh.onboarding)).not.toContain('Sub2API')
    expect(JSON.stringify(brandedEn.onboarding)).not.toContain('Sub2API')
  })

  it('保留明确的上游技术名称和插件协议说明', () => {
    const input = {
      setup: { title: 'Sub2API Setup' },
      admin: {
        plugins: { runtimeNotice: 'Sub2API host' },
        settings: { upstreamBillingProbe: { description: 'upstream Sub2API sites' } },
      },
    }
    expect(brandLocale(input)).toEqual({
      setup: { title: 'DaiGua Setup' },
      admin: input.admin,
    })
    expect(input.setup.title).toBe('Sub2API Setup')
  })
})
