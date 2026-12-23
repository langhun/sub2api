import { readFileSync, readdirSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const catalog = readFileSync(join(root, 'catalog.ts'), 'utf8')
const router = readFileSync(join(root, '../../../router/index.ts'), 'utf8')
const slugs = [...catalog.matchAll(/^\s+slug: '([a-z-]+)'/gm)].map((match) => match[1])
const capabilities = new Set([...router.matchAll(/^\s+path: '(\/[^':]*)'/gm)].map((match) => match[1]))
const assets = new Set(
  readdirSync(join(root, 'assets'), { recursive: true })
    .map((name) => name.replaceAll('\\', '/'))
    .filter((name) => /\.(?:png|webp)$/.test(name)),
)
const referencedAssets = new Set()
const errors = []

if (slugs.length === 0 || new Set(slugs).size !== slugs.length) errors.push('Catalog must contain unique topic slugs')

const dangerousMarkdown = /<\s*(?:script|iframe|object|embed|form|img|video|audio|source|picture)\b|\bon(?:error|load|click)\s*=|(?:javascript|vbscript|data:text\/html)\s*:/i
const exposedCredential = /\b(?:sk-(?!demo-)[A-Za-z0-9_-]{12,}|xai-[A-Za-z0-9_-]{12,}|eyJ[A-Za-z0-9_-]{16,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,})\b/i
const exposedEmail = /\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b/i
const retiredDomain = /(?:aiapipay|old\.aiapipay)\.com|api\.your-domain\.com|gateway\.example/i
const image = /!\[([^\]]*)\]\(([^)\s]+)(?:\s+["']([^"']*)["'])?\)/g
const internalLink = /(?<!!)\[[^\]]+\]\((\/[^\s)]+)\)/g
const screenshotSources = [...catalog.matchAll(/screenshot\('([^']+)', '([^']+)'/g)]
  .reduce((sources, [, slug, asset]) => {
    if (!sources.has(slug)) sources.set(slug, new Set())
    sources.get(slug).add(asset)
    return sources
  }, new Map())

for (const locale of ['zh', 'en']) {
  const folder = join(root, 'content', locale)
  const actual = readdirSync(folder).filter((name) => name.endsWith('.md')).sort()
  const expected = slugs.map((slug) => slug + '.md').sort()
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    errors.push(locale + ': article files do not match the catalog')
  }

  for (const filename of actual) {
    const slug = filename.slice(0, -3)
    const path = locale + '/' + filename
    const content = readFileSync(join(folder, filename), 'utf8')
    if (!/^<!-- beginner -->\s*\n[\s\S]+?\n<!-- reference -->\s*\n[\s\S]+$/.test(content)) errors.push(path + ': missing or empty reading view')
    if (dangerousMarkdown.test(content) || exposedCredential.test(content) || exposedEmail.test(content) || retiredDomain.test(content)) {
      errors.push(path + ': contains unsafe markup, a credential, or a retired domain')
    }

    const expectedImages = screenshotSources.get(slug) ?? new Set()
    const documentImages = new Set()
    for (const [, alt, url, caption] of content.matchAll(image)) {
      const asset = url.startsWith('asset:') ? url.slice('asset:'.length) : ''
      if (!asset || !assets.has(asset) || !expectedImages.has(asset)) errors.push(path + ': unregistered screenshot ' + url)
      if (!alt.trim() || !caption?.trim()) errors.push(path + ': screenshot requires alt text and a caption')
      documentImages.add(asset)
      referencedAssets.add(asset)
    }
    for (const asset of expectedImages) {
      if (!documentImages.has(asset)) errors.push(path + ': registered screenshot is unused: ' + asset)
    }

    for (const [, url] of content.matchAll(internalLink)) {
      const route = url.split(/[?#]/, 1)[0]
      const known = route.startsWith('/docs/') ? slugs.includes(route.slice('/docs/'.length)) : capabilities.has(route)
      if (!known) errors.push(path + ': unknown internal link ' + url)
    }
  }
}

for (const asset of assets) {
  if (!referencedAssets.has(asset)) errors.push('Unused screenshot: ' + asset)
}

if (errors.length) {
  errors.forEach((error) => console.error('- ' + error))
  process.exit(1)
}

console.log('Documentation check passed: ' + slugs.length + ' bilingual topics, ' + assets.size + ' screenshots.')
