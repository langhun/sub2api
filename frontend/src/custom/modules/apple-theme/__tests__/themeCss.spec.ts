import { afterEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import postcss from 'postcss'

const themeCss = readFileSync(resolve(__dirname, '../theme.css'), 'utf8')
const inlineCodeRules: postcss.Rule[] = []
const transparentTextSurfaceRules: postcss.Rule[] = []
const usageTooltipRules: postcss.Rule[] = []
const denseContentRules: postcss.Rule[] = []
const floatingSidebarRules: postcss.Rule[] = []
postcss.parse(themeCss).walkRules((rule) => {
  if (rule.selector.includes('code:not(pre code)')) inlineCodeRules.push(rule)
  if (rule.selector.includes('.dimension-cell') && rule.selector.includes('.summary-value')) {
    transparentTextSurfaceRules.push(rule)
  }
  if (rule.selector.includes('.usage-detail-tooltip-panel')) usageTooltipRules.push(rule)
  if (rule.selector.includes('[data-glass-content]')) denseContentRules.push(rule)
  if (rule.selector.includes('.sidebar') && rule.selector.includes('html[data-theme="apple"]')) floatingSidebarRules.push(rule)
})

describe('dense glass content', () => {
  function matchingDeclarations(element: Element, property: string) {
    const values: string[] = []
    for (const rule of denseContentRules) {
      if (element.matches(rule.selector)) {
        rule.walkDecls(property, declaration => { values.push(declaration.value) })
      }
    }
    return values
  }

  it('limits white layering to content while retaining stronger floating surfaces', () => {
    document.documentElement.dataset.theme = 'apple'
    document.body.innerHTML = '<header></header><main data-glass-content><div class="card"><div class="card"></div></div></main><div role="listbox"></div>'
    const content = document.querySelector('main')!
    const surface = matchingDeclarations(content, '--ui-surface').at(-1)!
    const innerSurface = matchingDeclarations(document.querySelector('.card .card')!, 'background').at(-1)!
    const alpha = (value: string) => Number(value.match(/\/\s*(\d+)%/)![1]) / 100
    // Combined white opacity should stay below 50%, even with an inner panel.
    expect(1 - (1 - alpha(surface)) * (1 - alpha(innerSurface))).toBeLessThan(0.5)
    expect(matchingDeclarations(content, '--ui-surface-strong')).toEqual([])
    for (const outside of document.querySelectorAll('header, [role="listbox"]')) {
      expect(matchingDeclarations(outside, '--ui-surface')).toEqual([])
    }
    document.documentElement.classList.add('dark')
    expect(matchingDeclarations(content, '--ui-surface')).toEqual([])
  })

  it.each([false, true])('uses theme text for labels and solid switch thumbs in dark=%s', (dark) => {
    document.documentElement.dataset.theme = 'apple'
    document.documentElement.classList.toggle('dark', dark)
    document.body.innerHTML = '<main data-glass-content><label class="input-label">User</label><button role="switch" aria-checked="false"><span class="bg-white"></span></button><button role="switch" aria-checked="true"><span class="bg-white"></span></button></main>'
    expect(matchingDeclarations(document.querySelector('label')!, 'color').at(-1)).toBe('var(--ui-control-text)')
    for (const thumb of document.querySelectorAll('button > span')) {
      expect(matchingDeclarations(thumb, 'background').at(-1)).toBe('#fff')
    }
    expect(matchingDeclarations(document.querySelector('[aria-checked="false"]')!, 'background')).not.toEqual([])
    expect(matchingDeclarations(document.querySelector('[aria-checked="true"]')!, 'background')).toEqual([])
  })

  it('does not apply content overrides to the default theme', () => {
    document.documentElement.dataset.theme = 'default'
    document.body.innerHTML = '<main data-glass-content><label class="input-label">User</label><button role="switch" aria-checked="false"><span class="bg-white"></span></button></main>'
    for (const element of document.querySelectorAll('main, main *')) {
      expect(denseContentRules.some(rule => element.matches(rule.selector))).toBe(false)
    }
  })

  it('keeps focus, hover and disabled state styles out of the page-specific input material', () => {
    postcss.parse(themeCss).walkRules(rule => {
      if (!rule.selector.includes('.usage-dashboard-shell')) return
      if (!/\.(input|select-trigger)\b|\sselect\b/.test(rule.selector)) return
      const stateProperties: string[] = []
      rule.walkDecls(/^(box-shadow|outline|opacity)$/, decl => { stateProperties.push(decl.prop) })
      expect(stateProperties).toEqual([])
    })
  })
})

afterEach(() => {
  document.documentElement.removeAttribute('data-theme')
  document.documentElement.removeAttribute('data-glass')
  document.documentElement.classList.remove('dark')
  document.body.innerHTML = ''
})

describe('glass inline code surfaces', () => {
  it.each([
    ['data-theme', 'apple', false],
    ['data-theme', 'apple', true],
    ['data-glass', '', false],
    ['data-glass', '', true],
  ] as const)('keeps %s=%s dark=%s text transparent without changing code blocks', (attribute, value, dark) => {
    document.documentElement.setAttribute(attribute, value)
    document.documentElement.classList.toggle('dark', dark)
    document.body.innerHTML = `
      <div class="card"><code class="sm:flex-1">LOCAL2026</code></div>
      <table><tbody><tr><td><code class="code">sk-example</code></td></tr></tbody></table>
      <article class="docs-markdown"><p><code>command</code></p><pre><code>block</code></pre></article>
      <span class="badge">Active</span>
    `

    for (const code of document.querySelectorAll('code:not(pre code)')) {
      const matches = inlineCodeRules.filter(rule => code.matches(rule.selector))
      expect(matches).toHaveLength(1)
      const backgrounds: postcss.Declaration[] = []
      matches[0]!.walkDecls('background', declaration => { backgrounds.push(declaration) })
      expect(backgrounds).toHaveLength(1)
      expect(backgrounds[0]!.value).toBe('transparent')
      expect(backgrounds[0]!.important).toBe(true)
    }
    for (const element of document.querySelectorAll('pre, pre code, .badge')) {
      expect(inlineCodeRules.some(rule => element.matches(rule.selector))).toBe(false)
    }
  })

  it('leaves the default theme untouched', () => {
    document.documentElement.dataset.theme = 'default'
    document.body.innerHTML = '<code>example</code>'
    const code = document.querySelector('code')!
    expect(inlineCodeRules.some(rule => code.matches(rule.selector))).toBe(false)
  })
})

describe('glass monitor text surfaces', () => {
  it('keeps monitor dimensions and summary values transparent', () => {
    expect(transparentTextSurfaceRules.length).toBeGreaterThanOrEqual(1)
    const backgrounds: postcss.Declaration[] = []
    transparentTextSurfaceRules.at(-1)!.walkDecls('background', declaration => { backgrounds.push(declaration) })
    expect(backgrounds).toHaveLength(1)
    expect(backgrounds[0]!.value).toBe('transparent')
    expect(backgrounds[0]!.important).toBe(true)

    const backgroundColors: postcss.Declaration[] = []
    transparentTextSurfaceRules.at(-1)!.walkDecls('background-color', declaration => { backgroundColors.push(declaration) })
    expect(backgroundColors).toHaveLength(1)
    expect(backgroundColors[0]!.value).toBe('transparent')
    expect(backgroundColors[0]!.important).toBe(true)
  })
})

describe('glass usage detail tooltip', () => {
  it('keeps cost details readable above transparent tables', () => {
    expect(usageTooltipRules.length).toBeGreaterThanOrEqual(3)
    const surfaceRule = usageTooltipRules.find(rule => !rule.selector.includes('.text-'))
    expect(surfaceRule).toBeDefined()
    const background = [...(surfaceRule?.nodes ?? [])].find(
      node => node.type === 'decl' && node.prop === 'background',
    ) as postcss.Declaration | undefined
    expect(background?.value).toBe('rgb(18 27 40 / 96%)')
    expect(background?.important).toBe(true)
    expect(surfaceRule?.nodes.some(node => node.type === 'decl' && node.prop === 'backdrop-filter')).toBe(true)
  })
})

describe('floating glass sidebar', () => {
  it('gives desktop navigation its own rounded surface and content clearance', () => {
    expect(themeCss).toContain('@media (min-width: 1024px)')
    expect(floatingSidebarRules.length).toBeGreaterThanOrEqual(2)
    const sidebarRule = floatingSidebarRules.find(rule => {
      let hasTop = false
      rule.walkDecls('top', () => { hasTop = true })
      return rule.selector.includes('html[data-theme="apple"] .sidebar') &&
        rule.selector.includes('html[data-glass] .sidebar') &&
        hasTop
    })
    expect(sidebarRule).toBeDefined()
    const declarations = new Map<string, string>()
    sidebarRule?.walkDecls(declaration => declarations.set(declaration.prop, declaration.value))
    expect(declarations.get('top')).toBe('12px')
    expect(declarations.get('bottom')).toBe('12px')
    expect(declarations.get('border-radius')).toBe('22px')
    expect(declarations.get('backdrop-filter')).toContain('blur(var(--glass-blur))')
    expect(themeCss).toContain('margin-left: calc(var(--app-sidebar-width) + 24px) !important')
  })
})

describe('shared glass controls', () => {
  it('uses Apple semantic tokens for buttons, inputs, and custom routing controls', () => {
    expect(themeCss).toContain('background: var(--ui-primary) !important;')
    expect(themeCss).toContain('background-image: none !important;')
    expect(themeCss).toContain('border: 1px solid color-mix(in srgb, var(--ui-text) 11%, transparent) !important;')
    expect(themeCss).toContain(':is(.routing-panel, .key-routing-cell)')
    expect(themeCss).toContain('--primary-color: var(--ui-primary);')
  })

  it('uses the same blue semantic accent for active navigation and selection controls', () => {
    expect(themeCss).toContain('background: color-mix(in srgb, var(--ui-primary) 12%, var(--ui-subglass)) !important;')
    expect(themeCss).toContain('color: var(--ui-primary) !important;')
    expect(themeCss).toContain('border-color: color-mix(in srgb, var(--ui-text) 16%, transparent) !important;')
  })

  it('defines Apple light and dark semantic tokens with Aqua reserved for ambient lighting', () => {
    expect(themeCss).toContain('--ui-bg: #f4f8fd;')
    expect(themeCss).toContain('--ui-primary: #0071e3;')
    expect(themeCss).toContain('--ui-primary-strong: #0066cc;')
    expect(themeCss).toContain('--ui-bg: #0c121b;')
    expect(themeCss).toContain('--ui-primary: #2997ff;')
    expect(themeCss).toContain('--ui-primary-strong: #3aa1ff;')
    expect(themeCss).toContain('--ui-fluid-1: #70a9a4;')
    expect(themeCss).toContain('--ui-fluid-2: #a9d5d0;')
    expect(themeCss).toContain('--ui-fluid-3: #e5f2f0;')
    expect(themeCss).toContain('--ui-success: #16876f;')
    expect(themeCss).toContain('--ui-danger: #c93434;')
    expect(themeCss).toContain('color-mix(in srgb, var(--ui-fluid-1) 12%, transparent)')
  })

  it('keeps the floating sidebar borderless and honors transparency preferences', () => {
    expect(themeCss).toContain('border: 0 !important;')
    expect(themeCss).toContain('@media (prefers-reduced-transparency: reduce), (prefers-contrast: more)')
  })

  it('normalizes legacy Tailwind primary utilities used by feature-local controls', () => {
    expect(themeCss).toContain('.bg-primary-500, .bg-primary-600')
    expect(themeCss).toContain('[class*="text-primary-"]')
    expect(themeCss).toContain('.border-primary-200, .border-primary-300')
  })
})
