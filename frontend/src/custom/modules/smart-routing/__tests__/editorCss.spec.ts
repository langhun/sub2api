import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { compileStyle } from 'vue/compiler-sfc'
import postcss from 'postcss'
import { describe, expect, it } from 'vitest'

const editorCssPath = resolve(process.cwd(), 'src/custom/modules/smart-routing/editor.css')

describe('smart-routing editor CSS', () => {
  it('preserves Apple key-editor selectors through Vue scoped-style compilation', () => {
    const source = readFileSync(editorCssPath, 'utf8')
    const result = compileStyle({
      source,
      filename: editorCssPath,
      id: 'data-v-key-editor-test',
      scoped: true
    })

    expect(result.errors).toEqual([])

    const selectors: string[] = []
    const rules = new Map<string, postcss.Rule>()
    postcss.parse(result.code).walkRules(rule => {
      for (const selector of rule.selectors) {
        selectors.push(selector)
        rules.set(selector, rule)
      }
    })
    const appleSelectors = selectors.filter(selector => selector.includes('html[data-theme="apple"]'))
    const appleModalSelector = 'html[data-theme="apple"] .modal-content:has(.key-editor-form)'
    const selectedProviderSelector =
      'html[data-theme="apple"] .key-editor-form [data-tour="key-form-provider"] input:checked:not(:disabled) + span:first-of-type'

    expect(appleSelectors).toContain(appleModalSelector)
    expect(appleSelectors).toContain('html[data-theme="apple"] .modal-content:has(.key-editor-form) .modal-header')
    expect(appleSelectors).toContain('html[data-theme="apple"] .modal-content:has(.key-editor-form) .modal-footer')
    expect(appleSelectors).toContain('html[data-theme="apple"] .key-editor-form .input')
    expect(appleSelectors).toContain('html[data-theme="apple"] .key-editor-form .routing-panel')
    expect(appleSelectors).toContain('html[data-theme="apple"] .key-editor-form .routing-strategy-icon')
    expect(appleSelectors).toContain('html[data-theme="apple"] .key-editor-form .routing-strategy-icon.green')
    expect(appleSelectors).toContain('html[data-theme="apple"] .key-editor-form .routing-strategy-icon.amber')
    expect(appleSelectors).toContain('html[data-theme="apple"] .key-editor-form .routing-strategy-icon.rose')
    expect(appleSelectors).toContain(
      'html[data-theme="apple"] .key-editor-form [data-tour="key-form-provider"] label > span:first-of-type'
    )
    expect(appleSelectors).toContain(selectedProviderSelector)
    expect(appleSelectors.every(selector => selector.includes('.key-editor-form'))).toBe(true)

    const baseProviderRule = rules.get(
      'html[data-theme="apple"] .key-editor-form [data-tour="key-form-provider"] label > span:first-of-type'
    )
    const selectedProviderRule = rules.get(selectedProviderSelector)
    const declarations = (rule: postcss.Rule | undefined) =>
      Object.fromEntries(
        rule?.nodes
          ?.filter((node): node is postcss.Declaration => node.type === 'decl')
          .map(node => [node.prop, node.value]) ?? []
      )
    const baseDeclarations = declarations(baseProviderRule)
    const selectedDeclarations = declarations(selectedProviderRule)
    const appleModalRule = rules.get(appleModalSelector)
    expect(declarations(appleModalRule)['backdrop-filter']).toBe('var(--ui-modal-filter, blur(28px))')
    expect(appleModalRule?.nodes?.find(
      (node): node is postcss.Declaration => node.type === 'decl' && node.prop === 'backdrop-filter'
    )?.important).toBe(true)
    expect(baseDeclarations.border).toBe('1px solid var(--key-editor-border)')
    expect(baseDeclarations.background).toBe('var(--key-editor-control-surface)')
    expect(baseProviderRule?.nodes?.find(
      (node): node is postcss.Declaration => node.type === 'decl' && node.prop === 'background'
    )?.important).toBe(true)
    expect(selectedDeclarations['border-color']).toContain('var(--ui-primary)')
    expect(selectedDeclarations.background).toContain('var(--ui-primary)')
    expect(selectedDeclarations['box-shadow']).toContain('var(--ui-primary)')
    expect(selectedProviderSelector).toContain(':not(:disabled)')

    const specificity = (selector: string) => [
      (selector.match(/#[\w-]+/g) ?? []).length,
      (selector.match(/\.[\w-]+|\[[^\]]+\]|:(?!:)[\w-]+(?:\([^)]*\))?/g) ?? []).length,
      (selector.match(/(?:^|[\s>+~])(?:[a-z][\w-]*)(?=[\s>+~.#[:]|$)/gi) ?? []).length
    ]
    expect(specificity(selectedProviderSelector)[1]).toBeGreaterThan(specificity(
      'html[data-theme="apple"] .key-editor-form [data-tour="key-form-provider"] label > span:first-of-type'
    )[1])

    const fieldset = document.createElement('fieldset')
    fieldset.dataset.tour = 'key-form-provider'
    const form = document.createElement('form')
    form.className = 'key-editor-form'
    const label = document.createElement('label')
    const input = document.createElement('input')
    input.type = 'radio'
    input.checked = true
    const tile = document.createElement('span')
    label.append(input, tile)
    fieldset.append(label)
    form.append(fieldset)
    const apple = document.createElement('html')
    apple.setAttribute('data-theme', 'apple')
    apple.append(form)
    expect(tile.matches(selectedProviderSelector)).toBe(true)
    input.disabled = true
    expect(tile.matches(selectedProviderSelector)).toBe(false)
    expect(tile.matches(baseProviderRule?.selector ?? '')).toBe(true)
  })
})
