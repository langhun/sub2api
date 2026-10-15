import { afterEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import postcss from 'postcss'

const themeCss = readFileSync(resolve(__dirname, '../theme.css'), 'utf8')
const root = postcss.parse(themeCss)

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

function matchingRules(element: Element, predicate: (selector: string) => boolean) {
  const matches: Array<{ rule: postcss.Rule; selector: string }> = []
  root.walkRules(rule => {
    if (isInsideMedia(rule)) return
    for (const selector of selectorBranches(rule.selector)) {
      if (predicate(selector) && element.matches(selector)) matches.push({ rule, selector })
    }
  })
  return matches
}

function isInsideMedia(rule: postcss.Rule) {
  let ancestor: postcss.Container | undefined = rule.parent
  while (ancestor && ancestor.type !== 'root') {
    if (ancestor.type === 'atrule' && ancestor.name === 'media') return true
    ancestor = ancestor.parent
  }
  return false
}

function declaration(rule: postcss.Rule, property: string) {
  return rule.nodes.find(
    node => node.type === 'decl' && node.prop === property,
  ) as postcss.Declaration | undefined
}

function tokenDeclaration(selector: string, token: string) {
  const declarations: string[] = []
  root.walkRules(rule => {
    if (isInsideMedia(rule)) return
    for (const branch of selectorBranches(rule.selector)) {
      if (branch !== selector) continue
      rule.walkDecls(token, item => declarations.push(item.value))
    }
  })
  return declarations
}

describe('Apple overlay surface contracts', () => {
  afterEach(() => {
    document.documentElement.removeAttribute('data-theme')
    document.documentElement.removeAttribute('data-glass')
    document.documentElement.classList.remove('dark')
    document.body.innerHTML = ''
  })

  it.each([
    ['light', false, 'html[data-theme="apple"]:not(.dark)', 'rgb(var(--ui-material-rgb) / 42%)'],
    ['dark', true, 'html[data-theme="apple"].dark', 'rgb(var(--ui-material-rgb) / 42%)'],
  ])('keeps ordinary surfaces translucent in %s mode', (_mode, dark, selector, expected) => {
    document.documentElement.dataset.theme = 'apple'
    document.documentElement.classList.toggle('dark', dark)
    expect(tokenDeclaration(selector, '--ui-surface')).toContain(expected)
  })

  it.each([
    ['light', false, 'rgb(232 241 244 / 96%)'],
    ['dark', true, 'rgb(26 36 47 / 96%)'],
  ])('uses the 96%% semantic overlay surface for modal and menu elements in %s mode', (_mode, dark, expected) => {
    document.documentElement.dataset.theme = 'apple'
    document.documentElement.classList.toggle('dark', dark)
    document.body.innerHTML = `
      <div class="modal-content"></div>
      <div class="dialog-container"></div>
      <div role="listbox"></div>
      <div class="dropdown-menu"></div>
      <div class="select-dropdown-portal"></div>
    `

    const elements = document.querySelectorAll('.modal-content, .dialog-container, [role="listbox"], .dropdown-menu, .select-dropdown-portal')
    for (const element of elements) {
      const matches = matchingRules(element, selector => selector.startsWith('html[data-theme="apple"]'))
      expect(matches.length).toBeGreaterThan(0)
      expect(matches.some(({ rule }) => declaration(rule, 'background')?.value === 'var(--ui-surface-strong)')).toBe(true)
    }

    const modeSelector = dark
      ? 'html[data-theme="apple"].dark'
      : 'html[data-theme="apple"]:not(.dark)'
    expect(tokenDeclaration(modeSelector, '--ui-surface-strong')).toContain(expected)
  })

  it('uses one opaque modal material and keeps modal header/footer transparent', () => {
    document.documentElement.dataset.theme = 'apple'
    document.body.innerHTML = `
      <section class="modal-content">
        <header class="modal-header"></header>
        <footer class="modal-footer"></footer>
      </section>
    `

    const modal = document.querySelector('.modal-content')!
    const modalRules = matchingRules(modal, selector => selector.endsWith('.modal-content'))
    expect(modalRules).toHaveLength(1)
    expect(declaration(modalRules[0]!.rule, 'background')?.value).toBe('var(--ui-surface-strong)')
    expect(declaration(modalRules[0]!.rule, '--ui-surface')?.value).toBe('var(--ui-surface-strong)')

    for (const element of document.querySelectorAll('.modal-header, .modal-footer')) {
      const rules = matchingRules(element, selector => selector.includes('.modal-header') || selector.includes('.modal-footer'))
      expect(rules.length).toBeGreaterThan(0)
      expect(rules.some(({ rule }) => declaration(rule, 'background')?.value === 'transparent')).toBe(true)
    }
  })
})
