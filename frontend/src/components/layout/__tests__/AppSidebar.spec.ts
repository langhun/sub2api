import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import zh from '@/i18n/locales/zh'
import { useAppStore } from '@/stores/app'
import type { PublicSettings } from '@/types'
import { billingModeToSettings } from '@/utils/siteBillingMode'
import AppSidebar from '../AppSidebar.vue'

enableAutoUnmount(afterEach)

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../AppSidebar.vue')
const componentSource = readFileSync(componentPath, 'utf8')
const stylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../style.css')
const styleSource = readFileSync(stylePath, 'utf8')

describe('AppSidebar custom SVG styles', () => {
  it('keeps the mobile shade above the isolated header and below the sidebar', () => {
    expect(componentSource).toContain('class="sidebar"')
    expect(componentSource).toContain('class="fixed inset-0 z-30 bg-black/50 lg:hidden"')
    expect(styleSource).toContain('@apply fixed inset-y-0 left-0 z-40;')
  })

  it('does not override uploaded SVG fill or stroke colors', () => {
    expect(componentSource).toContain('.sidebar-svg-icon {')
    expect(componentSource).toContain('color: currentColor;')
    expect(componentSource).toContain('display: block;')
    expect(componentSource).not.toContain('stroke: currentColor;')
    expect(componentSource).not.toContain('fill: none;')
  })
})

describe('AppSidebar scroll position persistence', () => {
  it('binds a template ref to the sidebar nav element', () => {
    expect(componentSource).toContain('ref="sidebarNavRef"')
    expect(componentSource).toContain('sidebar-nav')
  })

  it('declares sidebarNavRef in script setup', () => {
    expect(componentSource).toContain("const sidebarNavRef = ref<HTMLElement | null>(null)")
  })

  it('saves scroll position on beforeUnmount', () => {
    expect(componentSource).toContain('onBeforeUnmount')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('sidebarNavRef.value.scrollTop')
  })

  it('restores scroll position on mount', () => {
    expect(componentSource).toContain('onMounted')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('nextTick')
  })
})

describe('AppSidebar collapsible groups', () => {
  it('lets the user collapse a group even while a child route is active', () => {
    // The expand state must come from the user's override first, falling back
    // to the active-route heuristic only when the user has not clicked yet.
    expect(componentSource).toContain('const groupExpandOverrides = ref<Map<string, boolean>>(new Map())')
    expect(componentSource).not.toContain('expandedGroups.value.has(item.path) || isGroupActive(item)')
  })
})

describe('AppSidebar header styles', () => {
  it('does not clip the version badge dropdown', () => {
    const sidebarHeaderBlockMatch = styleSource.match(/\.sidebar-header\s*\{[\s\S]*?\n {2}\}/)
    const sidebarBrandBlockMatch = componentSource.match(/\.sidebar-brand\s*\{[\s\S]*?\n\}/)

    expect(sidebarHeaderBlockMatch).not.toBeNull()
    expect(sidebarBrandBlockMatch).not.toBeNull()
    expect(sidebarHeaderBlockMatch?.[0]).not.toContain('@apply overflow-hidden;')
    expect(sidebarHeaderBlockMatch?.[0]).toContain('overflow: visible;')
    expect(sidebarBrandBlockMatch?.[0]).not.toContain('overflow: hidden;')
  })
})

describe('AppSidebar version visibility', () => {
  it('only mounts the version badge for an administrator on an admin route', () => {
    expect(componentSource).toMatch(/<VersionBadge\s+v-if="isAdmin && route\.meta\.requiresAdmin === true"\s+:version="siteVersion"/)
  })
})

describe('AppSidebar label sizing', () => {
  it('lets labels use the available width before truncating', () => {
    expect(componentSource).toContain('flex: 1 1 auto;')
    expect(componentSource).toContain('max-width: none;')
    expect(componentSource).toContain('flex-basis: 0;')
  })
})

describe('AppSidebar theme controls', () => {
  it('does not expose a user theme-style override', () => {
    expect(componentSource).not.toContain('toggleThemeStyle')
    expect(componentSource).not.toContain('theme-style-change')
    expect(componentSource).not.toContain("t('nav.classicTheme')")
    expect(componentSource).not.toContain("t('nav.glassTheme')")
  })
})

describe('AppSidebar subscription feature flag', () => {
  it('gates the My Subscriptions entry behind the subscription public-settings flag', () => {
    expect(componentSource).toContain('const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)')
    expect(componentSource).toMatch(/path: '\/subscriptions'[^\n]*featureFlag: flagSubscription/)
  })

  it('also hides the admin Subscription Management entry on recharge-only sites', () => {
    expect(componentSource).toMatch(/path: '\/admin\/subscriptions'[^\n]*featureFlag: flagSubscription/)
  })

  it.each([
    ['recharge_only', '余额充值'],
    ['subscription_only', '订阅'],
    ['recharge_and_subscription', '充值订阅']
  ] as const)('shows the purchase label and opens /purchase in %s mode', async (mode, label) => {
    const pinia = createPinia()
    useAppStore(pinia).cachedPublicSettings = {
      payment_enabled: true,
      ...billingModeToSettings(mode)
    } as PublicSettings
    const i18n = createI18n({ legacy: false, locale: 'zh', messages: { zh } })
    const page = { template: '<div />' }
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/purchase', component: page },
        { path: '/:pathMatch(.*)*', component: page }
      ]
    })
    await router.push('/dashboard')
    const wrapper = mount(AppSidebar, {
      global: { plugins: [pinia, i18n, router], stubs: { ThemeSwitcher: true } }
    })

    const purchaseLink = wrapper.get('a[href="/purchase"]')
    expect(purchaseLink.text()).toBe(label)
    await purchaseLink.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/purchase')
  })
})

describe('AppSidebar MCP entry', () => {
  it('uses the MCP logo and shows the entry only when the deployment enables MCP', () => {
    expect(componentSource).toContain("render: () => h(Icon, { name: 'mcp' })")
    expect(componentSource).toContain('const flagMCP = makeSidebarFlag(FeatureFlags.mcp)')
    expect(componentSource).toMatch(/path: '\/settings\/mcp'[^\n]*icon: MCPIcon, featureFlag: flagMCP/)
    expect(componentSource).toMatch(/if \(flagMCP\(\)\) filtered\.push\(\{ path: '\/settings\/mcp'[^\n]*icon: MCPIcon/)
    expect(componentSource).not.toMatch(/path: '\/settings\/mcp'[^\n]*PluginIcon/)
  })
})
