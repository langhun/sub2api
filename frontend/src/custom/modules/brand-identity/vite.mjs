import { defaultSiteLogo, defaultSiteName } from './identity.ts'
export { normalizeSiteBranding } from './identity.ts'

/** Brand the fallback HTML too: settings injection may time out before JS loads. */
/** @returns {import('vite').Plugin} */
export function siteIdentityPlugin() {
  return {
    name: 'custom-site-identity',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        if (!req.url) {
          next()
          return
        }

        const target = new URL(req.url, 'http://vite.local')
        if (target.pathname !== '/logo.svg' && target.pathname !== '/favicon.ico') {
          next()
          return
        }

        target.pathname = defaultSiteLogo
        res.statusCode = 302
        res.setHeader('Location', `${target.pathname}${target.search}`)
        res.setHeader('Cache-Control', 'no-store')
        res.end()
      })
    },
    config: () => ({
      define: { __SITE_COPYRIGHT_YEAR__: JSON.stringify(new Date().getFullYear()) },
    }),
    transformIndexHtml: {
      order: 'pre',
      handler: (html) => html
        .replace(/<title>[^<]*<\/title>/i, `<title>${defaultSiteName} - AI API Gateway</title>`)
        .replace(/(<link\s+rel=["']icon["'][^>]*href=)["'][^"']*["']/i, `$1"${defaultSiteLogo}"`),
    },
  }
}
