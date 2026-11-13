import type { Plugin } from 'vite'

export function addRocketLoaderExclusion(html: string): string {
  return html.replace(/<script\b([^>]*)>/gi, (tag, attributes: string) => {
    if (!/\btype\s*=\s*(["'])module\1/i.test(attributes) || /\bdata-cfasync(?:\s*=|\s|$)/i.test(attributes)) {
      return tag
    }
    return `<script data-cfasync="false"${attributes}>`
  })
}

export function rocketLoaderCompatibilityPlugin(): Plugin {
  return {
    name: 'custom-cloudflare-rocket-loader-compatibility',
    transformIndexHtml: {
      order: 'post',
      handler: addRocketLoaderExclusion,
    },
  }
}
