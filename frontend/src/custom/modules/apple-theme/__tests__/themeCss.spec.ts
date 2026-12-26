import { afterEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import postcss from 'postcss'

const themeCss = readFileSync(resolve(__dirname, '../theme.css'), 'utf8')
const themeRoot = postcss.parse(themeCss)
const sharedCss = postcss.parse(readFileSync(resolve(__dirname, '../../../../style.css'), 'utf8'))
const inlineCodeRules: postcss.Rule[] = []
const transparentTextSurfaceRules: postcss.Rule[] = []
const usageTooltipRules: postcss.Rule[] = []
const denseContentRules: postcss.Rule[] = []
const floatingSidebarRules: postcss.Rule[] = []
themeRoot.walkRules((rule) => {
  if (rule.selector.includes('code:not(pre code)')) inlineCodeRules.push(rule)
  if (rule.selector.includes('.dimension-cell') && rule.selector.includes('.summary-value')) {
    transparentTextSurfaceRules.push(rule)
  }
  if (rule.selector.includes('.usage-detail-tooltip-panel')) usageTooltipRules.push(rule)
  if (rule.selector.includes('[data-glass-content]')) denseContentRules.push(rule)
  if (rule.selector.includes('.sidebar') && rule.selector.includes('html[data-theme="apple"]')) floatingSidebarRules.push(rule)
})

function selectorBranches(selectorList: string) {
  const branches: string[] = []
  let start = 0
  let parentheses = 0
  let brackets = 0
  let quote = ''

  for (let index = 0; index < selectorList.length; index += 1) {
    const char = selectorList[index]!
    if (quote) {
      if (char === quote && selectorList[index - 1] !== '\\') quote = ''
      continue
    }
    if (char === '"' || char === "'") quote = char
    else if (char === '(') parentheses += 1
    else if (char === ')') parentheses -= 1
    else if (char === '[') brackets += 1
    else if (char === ']') brackets -= 1
    else if (char === ',' && parentheses === 0 && brackets === 0) {
      branches.push(selectorList.slice(start, index).trim())
      start = index + 1
    }
  }
  branches.push(selectorList.slice(start).trim())
  return branches
}

function matchingRules(
  element: Element,
  predicate: (selector: string) => boolean = () => true,
  normalizeForDom: (selector: string) => string = selector => selector,
  mediaParams?: string,
) {
  const matches: Array<{ rule: postcss.Rule; selector: string }> = []
  themeRoot.walkRules(rule => {
    if (findMediaParams(rule) !== mediaParams) return
    for (const selector of selectorBranches(rule.selector)) {
      if (predicate(selector) && element.matches(normalizeForDom(selector))) matches.push({ rule, selector })
    }
  })
  return matches
}

function declaration(rule: postcss.Rule, property: string) {
  return rule.nodes.find(
    node => node.type === 'decl' && node.prop === property,
  ) as postcss.Declaration | undefined
}

function declarationsForSelector(selector: string, property: string, mediaParams?: string) {
  const values: string[] = []
  themeRoot.walkRules(rule => {
    const enclosingMedia = findMediaParams(rule)
    if (mediaParams ? enclosingMedia !== mediaParams : enclosingMedia !== undefined) return
    if (!selectorBranches(rule.selector).includes(selector)) return
    rule.walkDecls(property, item => values.push(item.value))
  })
  return values
}

function findMediaParams(rule: postcss.Rule) {
  let ancestor: postcss.Container | undefined = rule.parent
  while (ancestor && ancestor.type !== 'root') {
    if (ancestor.type === 'atrule' && ancestor.name === 'media') return ancestor.params
    ancestor = ancestor.parent
  }
  return undefined
}

function isInsideMedia(rule: postcss.Rule) {
  return findMediaParams(rule) !== undefined
}

function resolvePaint(value: string, rootSelector: string): string {
  const reference = /^var\((--[\w-]+)(?:,\s*(.+))?\)$/.exec(value)
  if (!reference) return value
  const [, token, fallback = ''] = reference
  const aliases = ':is(html[data-theme="apple"], html[data-glass])'
  const tokenValue = [
    ...declarationsForSelector(rootSelector, token!),
    ...declarationsForSelector(aliases, token!),
  ].at(-1)
  return resolvePaint(tokenValue ?? fallback, rootSelector)
}

function srgb(hex: string): number[] {
  if (hex === 'white') return [255, 255, 255]
  const digits = hex.slice(1)
  if (digits.length === 3) return [...digits].map(channel => parseInt(channel.repeat(2), 16))
  return [0, 2, 4].map(start => parseInt(digits.slice(start, start + 2), 16))
}

function contrast(foreground: number[], background: number[]): number {
  const relativeLuminance = (rgb: number[]) => rgb
    .map(channel => channel / 255)
    .map(channel => channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4)
    .reduce((sum, channel, index) => sum + channel * [0.2126, 0.7152, 0.0722][index]!, 0)
  const foregroundLuminance = relativeLuminance(foreground)
  const backgroundLuminance = relativeLuminance(background)
  return (Math.max(foregroundLuminance, backgroundLuminance) + 0.05)
    / (Math.min(foregroundLuminance, backgroundLuminance) + 0.05)
}

describe('sidebar action alignment', () => {
  it.each([false, true])('aligns button labels with navigation links in dark=%s', (dark) => {
    document.documentElement.dataset.theme = 'apple'
    document.documentElement.classList.toggle('dark', dark)
    document.body.innerHTML = '<aside class="sidebar"><a class="sidebar-link"><span class="sidebar-label">菜单</span></a><button class="sidebar-link"><span class="sidebar-label">深色模式</span></button></aside>'

    for (const control of document.querySelectorAll('.sidebar-link')) {
      const alignment = matchingRules(control)
        .map(({ rule }) => declaration(rule, 'text-align')?.value)
        .filter(Boolean)
        .at(-1)
      expect(alignment).toBe('start')
    }
  })
})

describe('dense glass content', () => {
  function matchingDeclarations(element: Element, property: string) {
    const values: string[] = []
    for (const rule of denseContentRules) {
      if (
        !isInsideMedia(rule) &&
        selectorBranches(rule.selector).some(selector => element.matches(selector))
      ) {
        rule.walkDecls(property, declaration => { values.push(declaration.value) })
      }
    }
    return values
  }

  it('preserves translucent ordinary content surfaces and removes nested glass layering', () => {
    document.documentElement.dataset.theme = 'apple'
    document.body.innerHTML = '<header></header><main data-glass-content><div class="card"><div class="card"></div></div></main><div role="listbox"></div>'
    const content = document.querySelector('main')!
    const surface = matchingDeclarations(content, '--ui-surface').at(-1)!
    const innerCard = document.querySelector('.card .card')!
    const innerSurface = matchingDeclarations(innerCard, 'background').at(-1)!
    expect(surface).toBe('rgb(var(--ui-material-rgb) / 68%)')
    expect(matchingDeclarations(content, '--ui-content-filter').at(-1)).toBe('none')
    expect(innerSurface).toBe('transparent')
    for (const outside of document.querySelectorAll('header, [role="listbox"]')) {
      expect(matchingDeclarations(outside, '--ui-surface')).toEqual([])
    }
    document.documentElement.classList.add('dark')
    expect(matchingDeclarations(content, '--ui-surface').at(-1)).toBe('rgb(var(--ui-material-rgb) / 72%)')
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
  it('shares the rounded navigation surface across viewports with desktop content clearance', () => {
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
    expect(isInsideMedia(sidebarRule!)).toBe(false)
    const declarations = new Map<string, string>()
    sidebarRule?.walkDecls(declaration => declarations.set(declaration.prop, declaration.value))
    expect(declarations.get('top')).toBe('12px')
    expect(declarations.get('bottom')).toBe('12px')
    expect(declarations.get('border-radius')).toBe('22px')
    expect(declarationsForSelector('html[data-theme="apple"] .sidebar', 'backdrop-filter')).toEqual(['var(--ui-nav-filter)'])
    expect(declarationsForSelector('html[data-theme="apple"] .app-header', 'backdrop-filter')).toEqual(['var(--ui-nav-filter)'])
    expect(themeCss).toContain('margin-left: calc(var(--app-sidebar-width) + 24px) !important')
  })

  it.each(['html[data-theme="apple"]', 'html[data-glass]'])('keeps the mobile island inside safe areas and fully offscreen when closed (%s)', (root) => {
    const media = '(max-width: 1023px)'
    const sidebar = `${root} .sidebar`
    expect(declarationsForSelector(sidebar, 'height', media)).toEqual(['auto'])
    expect(declarationsForSelector(sidebar, 'top', media)).toEqual(['max(12px, env(safe-area-inset-top, 0px))'])
    expect(declarationsForSelector(sidebar, 'bottom', media)).toEqual(['max(12px, env(safe-area-inset-bottom, 0px))'])
    expect(declarationsForSelector(`${sidebar}[class~="-translate-x-full"]`, '--tw-translate-x', media))
      .toEqual(['calc(-100% - var(--sidebar-island-left) - 12px)'])
    expect(declarationsForSelector(`${root} .app-main-content`, 'margin-left', media)).toEqual([])
  })
})

describe('glass layer readability and modal stacking', () => {
  it.each(['apple', 'default'])('avoids nested backdrop filters only around Apple tables (%s)', (theme) => {
    document.documentElement.dataset.theme = theme
    document.body.innerHTML = `
      <div class="card" id="ordinary"></div>
      <div class="card" id="outer"><div class="table-scroll-container" id="inner">
        <div class="table-wrapper"></div>
      </div></div>
    `
    for (const id of ['outer', 'inner']) {
      const rules = matchingRules(document.getElementById(id)!, selector => selector.includes(':has(.table-wrapper)'))
      expect(rules).toHaveLength(theme === 'apple' ? 1 : 0)
      if (theme === 'apple') {
        expect(declaration(rules[0]!.rule, 'backdrop-filter')?.value).toBe('none')
        expect(declaration(rules[0]!.rule, '-webkit-backdrop-filter')?.value).toBe('none')
      }
    }
    expect(matchingRules(document.getElementById('ordinary')!, selector => selector.includes(':has(.table-wrapper)'))).toHaveLength(0)
  })

  it.each([
    ['light', 'html[data-theme="apple"]:not(.dark)'],
    ['dark', 'html[data-theme="apple"].dark'],
  ])('uses modal blur(28px) in ordinary %s mode', (_mode, selector) => {
    expect(declarationsForSelector(selector, '--ui-modal-filter')).toContain('blur(28px)')

    const modal = document.createElement('div')
    modal.className = 'modal-content'
    document.documentElement.dataset.theme = 'apple'
    document.body.append(modal)
    const modalRule = matchingRules(modal, branch =>
      branch === 'html[data-theme="apple"] .modal-content',
    )
    expect(modalRule).toHaveLength(1)
    expect(declaration(modalRule[0]!.rule, 'backdrop-filter')?.value).toBe('var(--ui-modal-filter)')
    modal.remove()
    document.documentElement.removeAttribute('data-theme')
  })

  it.each([
    ['light', ':root:is([data-theme="apple"], [data-glass]):not(.dark)'],
    ['light content', ':root:is([data-theme="apple"], [data-glass]):not(.dark) [data-glass-content]'],
    ['dark', ':root:is([data-theme="apple"], [data-glass]).dark'],
    ['dark content', ':root:is([data-theme="apple"], [data-glass]).dark [data-glass-content]'],
  ])('disables modal blur in reduced-transparency/contrast for %s root scope', (_scope, selector) => {
    const media = '(prefers-reduced-transparency: reduce), (prefers-contrast: more)'
    expect(declarationsForSelector(selector, '--ui-modal-filter', media)).toEqual(['none'])
    expect(declarationsForSelector(selector, '--ui-sticky-filter', media)).toEqual(['none'])
    expect(declarationsForSelector(selector, '--ui-table-sticky', media).at(-1)).toMatch(/^#[a-f0-9]{6}$/)
  })

  it.each(['apple', 'default'])('keeps table cells transparent at rest and enables frosted sticky glass only on scrolled sides (%s)', (theme) => {
    for (const selector of ['html[data-theme="apple"]:not(.dark)', 'html[data-theme="apple"].dark']) {
      expect(declarationsForSelector(selector, '--ui-sticky-filter').at(-1)).toContain('blur(')
      expect(declarationsForSelector(selector, '--ui-table-sticky').at(-1)).toMatch(/^rgb\(var\(--ui-material-rgb\) \/ \d+%\)$/)
    }
    document.documentElement.dataset.theme = theme
    document.body.innerHTML = `
      <div class="usage-dashboard-shell">
        <div class="table-wrapper">
          <table class="data-table">
            <thead class="table-header"><tr><th class="sticky-header-cell sticky-col sticky-col-left"></th><th class="sticky-header-cell"></th></tr></thead>
            <tbody class="table-body">
              <tr data-row-id="1" aria-selected="true">
                <td class="sticky-col sticky-col-left"></td><td class="regular-cell"></td><td class="sticky-col sticky-col-right"></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    `
    const tableRules = (element: Element) => matchingRules(element, selector => selector.includes('.data-table'))
    const wrapper = document.querySelector('.table-wrapper')!
    const body = document.querySelector('.table-body')!
    const bodyRules = matchingRules(body, selector => selector.includes('.table-body'))
    if (theme === 'default') {
      expect(bodyRules).toHaveLength(0)
      for (const element of document.querySelectorAll('.table-header, .sticky-header-cell, [data-row-id], td')) {
        expect(tableRules(element)).toHaveLength(0)
      }
      return
    }

    expect(bodyRules).toHaveLength(1)
    const bodyRule = bodyRules[0]!.rule
    expect(declaration(bodyRule, 'background')).toMatchObject({ value: 'var(--table-body-fill)', important: true })
    expect(declaration(bodyRule, '--table-body-fill')?.value).toBe('transparent')
    expect(declaration(bodyRule, '--table-hover-fill')?.value).toBe('var(--ui-table-hover)')
    expect(declaration(bodyRule, '--table-selected-fill')?.value).toBe('var(--ui-table-selected)')

    // 静止态：表身所有单元格（含固定列）保持透明，直接承接外层统一液态玻璃表面
    for (const cell of document.querySelectorAll('tbody .sticky-col-left, tbody .regular-cell, tbody .sticky-col-right')) {
      const fills = tableRules(cell).map(({ rule }) => declaration(rule, 'background')).filter(Boolean)
      expect(fills.at(-1)).toMatchObject({ value: 'transparent', important: true })
      const filters = tableRules(cell).map(({ rule }) => declaration(rule, 'backdrop-filter')).filter(Boolean)
      expect(filters).toHaveLength(0)
    }

    // 横向滚动后：仅对应侧固定列激活磨砂底与模糊
    wrapper.classList.add('is-scrolled-left', 'is-scrolled-right')
    const leftCell = document.querySelector('tbody .sticky-col-left')!
    const rightCell = document.querySelector('tbody .sticky-col-right')!
    const regularCell = document.querySelector('tbody .regular-cell')!
    for (const pinned of [leftCell, rightCell]) {
      const filters = tableRules(pinned).map(({ rule }) => declaration(rule, 'backdrop-filter')).filter(Boolean)
      expect(filters.at(-1)?.value).toBe('var(--ui-sticky-filter)')
      const fills = tableRules(pinned).map(({ rule }) => declaration(rule, 'background')).filter(Boolean)
      expect(fills.at(-1)?.value).toBe('var(--ui-table-sticky-selected)')
    }
    expect(tableRules(regularCell).map(({ rule }) => declaration(rule, 'backdrop-filter')).filter(Boolean)).toHaveLength(0)

    const headerRule = tableRules(document.querySelector('.table-header')!)[0]!.rule
    expect(declaration(headerRule, 'background')).toMatchObject({ value: 'transparent', important: true })
    expect(declaration(headerRule, 'backdrop-filter')?.value).toBe('none')
    const headerCellRules = tableRules(document.querySelector('.sticky-header-cell.sticky-col-left')!)
    expect(headerCellRules.map(({ rule }) => declaration(rule, 'background')).filter(Boolean).at(-1)).toMatchObject({
      value: 'var(--ui-table-header-scrolled)',
      important: true,
    })
    expect(headerCellRules.map(({ rule }) => declaration(rule, 'backdrop-filter')).filter(Boolean).at(-1)?.value).toBe('var(--ui-sticky-filter)')
  })

  it('keeps the Apple modal overlay z-index declaration overridable by inline stacking', () => {
    document.documentElement.dataset.theme = 'apple'
    document.body.innerHTML = '<div class="modal-overlay"></div>'
    const overlay = document.querySelector('.modal-overlay')!
    const overlayRules = matchingRules(overlay, selector => selector.endsWith('.modal-overlay'))
    expect(overlayRules).toHaveLength(1)
    const zIndex = declaration(overlayRules[0]!.rule, 'z-index')
    expect(zIndex?.value).toBe('50')
    expect(zIndex?.important).not.toBe(true)
  })
})

describe('shared glass controls', () => {
  it('uses Apple semantic tokens for buttons, inputs, and custom routing controls', () => {
    expect(themeCss).toContain('--btn-primary-bg: var(--ui-primary);')
    expect(themeCss).toContain('--btn-primary-bg-hover: var(--ui-primary-strong);')
    expect(themeCss).toContain('--btn-secondary-bg: var(--ui-subglass);')
    expect(themeCss).toContain('border: 1px solid color-mix(in srgb, var(--ui-text) 11%, transparent) !important;')
    expect(themeCss).toContain(':is(.routing-panel, .key-routing-cell)')
    expect(themeCss).toContain('--primary-color: var(--ui-primary);')
  })

  it('uses the same blue semantic accent for active navigation and selection controls', () => {
    expect(themeCss).toContain('background: color-mix(in srgb, var(--ui-primary) 12%, var(--ui-subglass)) !important;')
    expect(themeCss).toContain('color: var(--ui-primary-text) !important;')
    expect(themeCss).toContain('border-color: color-mix(in srgb, var(--ui-text) 16%, transparent) !important;')
  })

  it('defines Apple light and dark semantic tokens with Aqua reserved for ambient lighting', () => {
    expect(themeCss).toContain('--ui-bg: #f4f8fd;')
    expect(themeCss).toContain('--ui-primary: #0071e3;')
    expect(themeCss).toContain('--ui-primary-strong: #0066cc;')
    expect(themeCss).toContain('--ui-bg: #0c121b;')
    expect(themeCss).toContain('--ui-primary: #2997ff;')
    expect(themeCss).toContain('--ui-primary-strong: #3aa1ff;')
    expect(themeCss).toContain('--ui-fluid-1: #7aa8a4;')
    expect(themeCss).toContain('--ui-fluid-2: #a9d0cf;')
    expect(themeCss).toContain('--ui-fluid-3: #e5f2f0;')
    expect(themeCss).toContain('--ui-success: #10755d;')
    expect(themeCss).toContain('--ui-danger: #c93434;')
    expect(themeCss).toContain('color-mix(in srgb, var(--ui-fluid-1) 12%, transparent)')
    for (const selector of ['html[data-theme="apple"]:not(.dark)', 'html[data-theme="apple"].dark']) {
      for (const token of ['--ui-surface', '--ui-nav-surface', '--ui-table-sticky']) {
        expect(declarationsForSelector(selector, token).at(-1)).toContain('var(--ui-material-rgb)')
      }
    }
  })

  it('keeps the floating sidebar borderless and honors transparency preferences', () => {
    expect(themeCss).toContain('border: 0 !important;')
    expect(themeCss).toContain('@media (prefers-reduced-transparency: reduce), (prefers-contrast: more)')
  })

  it('isolates channel monitor matrix tooltips from the global inverted tooltip rule', () => {
    expect(themeCss).toContain('.matrix-floating-tooltip')
    expect(themeCss).toMatch(/matrix-floating-tooltip[\s\S]*background:[^;]+!important/)
    expect(themeCss).toMatch(/matrix-floating-tooltip[\s\S]*color:[^;]+!important/)
    expect(themeCss).toMatch(/matrix-floating-tooltip[\s\S]*max-width:[^;]+!important/)
  })

  it('keeps filled primary action text readable on both dark-mode action backgrounds', () => {
    const root = 'html[data-theme="apple"].dark'
    document.documentElement.dataset.theme = 'apple'
    document.documentElement.classList.add('dark')
    document.body.innerHTML = '<button class="bg-primary-600 text-white">Continue</button>'
    const action = document.querySelector('button')!

    const utilityColor = matchingRules(action, selector => selector.includes('.bg-primary-'))
      .map(({ rule }) => declaration(rule, 'color')?.value)
      .find(Boolean) ?? '#fff'
    let sharedColor = '#fff'
    sharedCss.walkRules('.btn-primary', rule => {
      sharedColor = declaration(rule, 'color')?.value ?? sharedColor
    })

    for (const value of [utilityColor, sharedColor]) {
      const foreground = srgb(resolvePaint(value, root))
      for (const background of ['--ui-primary', '--ui-primary-strong']) {
        const fill = srgb(resolvePaint(`var(${background})`, root))
        expect(contrast(foreground, fill)).toBeGreaterThanOrEqual(4.5)
      }
    }
  })

  it.each([
    ['light', 'html[data-theme="apple"]:not(.dark)', [181, 214, 220], [203, 224, 233]],
    ['dark', 'html[data-theme="apple"].dark', [36, 58, 75], [46, 71, 97]],
  ] as const)('keeps small Apple navigation accent text readable on %s glass', (_mode, root, hoverFill, activeFill) => {
    // Check against representative composites of the nav and subglass over fluid.
    for (const [state, fill] of [['.sidebar-link:hover', hoverFill], ['.sidebar-link-active', activeFill]] as const) {
      const color = declarationsForSelector(`${root} ${state}`, 'color').at(-1) ?? ''
      expect(contrast(srgb(resolvePaint(color, root)), [...fill])).toBeGreaterThanOrEqual(4.5)
    }
  })

  it('keeps small light placeholder text readable after compositing', () => {
    const root = 'html[data-theme="apple"]:not(.dark)'
    const selector = 'html[data-theme="apple"] .input::placeholder'
    const fill = [220, 234, 232]
    const paint = srgb(resolvePaint(declarationsForSelector(selector, 'color').at(-1) ?? '', root))
    const opacity = Number(declarationsForSelector(selector, 'opacity').at(-1) ?? 1)
    const text = paint.map((channel, index) => channel * opacity + fill[index]! * (1 - opacity))
    expect(contrast(text, fill)).toBeGreaterThanOrEqual(4.5)
  })

  it.each([false, true])('applies primary text utilities without recoloring hover-only links at rest (dark=%s)', (dark) => {
    document.documentElement.dataset.theme = 'apple'
    document.documentElement.classList.toggle('dark', dark)
    document.body.innerHTML = `
      <a class="text-primary-600">Accent</a>
      <a class="text-gray-900 hover:text-primary-600 dark:hover:text-primary-400">Brand</a>
      <a class="dark:text-primary-400">Dark-only accent</a>
    `
    const [accent, brand, darkOnly] = document.querySelectorAll('a')
    const accentColorRules = (element: Element) => matchingRules(element, selector => selector.includes('text-primary-'))
      .filter(({ rule }) => declaration(rule, 'color'))
    expect(accentColorRules(accent!)).not.toHaveLength(0)
    expect(accentColorRules(brand!)).toHaveLength(0)
    expect(accentColorRules(darkOnly!).length > 0).toBe(dark)
    const hoveredColor = matchingRules(brand!, selector => selector.endsWith(':hover'), selector => selector.replace(/:hover$/, ''))
      .some(({ rule }) => declaration(rule, 'color'))
    expect(hoveredColor).toBe(true)
  })

  it('defines semantic button, checkbox, badge, dialog footer, and popover surface contracts', () => {
    expect(themeCss).toContain('--btn-danger-bg: var(--ui-danger);')
    expect(themeCss).toContain('--btn-outline-danger-text: var(--ui-danger-text);')
    expect(themeCss).toContain('--btn-success-bg: var(--ui-success);')
    expect(themeCss).toContain('--btn-warning-bg: var(--ui-warning);')
    expect(themeCss).toContain('accent-color: var(--ui-primary);')
    expect(themeCss).toContain('.badge-gray')
    expect(themeCss).toContain('.dialog-footer')
    expect(themeCss).toContain('.date-picker-dropdown .date-picker-apply')

    // Hand-built floating popovers at any z-index share --ui-surface-strong
    document.documentElement.dataset.theme = 'apple'
    document.body.innerHTML = `
      <div id="p1" class="absolute shadow-lg bg-white"></div>
      <div id="p2" class="fixed shadow-xl dark:bg-dark-800"></div>
      <footer id="df" class="dialog-footer"></footer>
    `
    for (const id of ['p1', 'p2']) {
      const rules = matchingRules(document.getElementById(id)!, selector => selector.includes('shadow-'))
      expect(rules.some(({ rule }) => declaration(rule, 'background')?.value === 'var(--ui-surface-strong)')).toBe(true)
    }
    const footerRules = matchingRules(document.getElementById('df')!, selector => selector.includes('.dialog-footer'))
    expect(footerRules.some(({ rule }) => declaration(rule, 'background')?.value === 'transparent')).toBe(true)
  })

  it('keeps the ambient fluid layer behind all page content via isolated #app stacking context', () => {
    expect(declarationsForSelector('html[data-theme="apple"] #app', 'isolation')).toContain('isolate')
    expect(declarationsForSelector('html[data-theme="apple"] [data-glass-ambient]', 'z-index')).toContain('-1')
    expect(themeCss).toContain('pre:not([data-terminal-code])')
  })

  it('normalizes legacy Tailwind primary background and border utilities', () => {
    expect(themeCss).toContain('.bg-primary-500, .bg-primary-600')
    expect(themeCss).toContain('.border-primary-200, .border-primary-300')
  })

  it('suppresses Apple navigation transitions and quick-action movement when reduced motion is requested', () => {
    document.documentElement.dataset.theme = 'apple'
    document.body.innerHTML = '<header class="app-header"></header><div class="quick-action"><button>Open</button></div>'
    const [header, action] = document.querySelectorAll('header, button')
    const preference = '(prefers-reduced-motion: reduce)'
    const transitions = matchingRules(header!, () => true, selector => selector, preference)
    expect(transitions.some(({ rule }) => declaration(rule, 'transition')?.value === 'none')).toBe(true)
    const hoveredAction = matchingRules(action!, selector => selector.endsWith(':hover'), selector => selector.replace(/:hover$/, ''), preference)
    expect(hoveredAction.some(({ rule }) => declaration(rule, 'transform')?.value === 'none')).toBe(true)
  })
})
