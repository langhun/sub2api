import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AppleThemeSettingsPanel from '../admin/AppleThemeSettingsPanel.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('AppleThemeSettingsPanel', () => {
  it.each([
    [{}, true],
    [{ theme_style: 'glass' }, true],
    [{ theme_style: 'classic' }, false],
    [{ theme_style: 'classic', enable_apple_theme: true }, true],
    [{ theme_style: 'glass', enable_apple_theme: false }, false],
  ] as const)('preserves the effective style when saving %o', async (settings, enabled) => {
    const { appleThemeSettingsPanels: [panel] } = await import('../settings')
    for (const mode of ['auto', 'light', 'dark', 'time', 'invalid']) {
      const form = panel.fromSettings({ ...settings, default_theme_mode: mode })
      expect(panel.toPayload(form)).toEqual({
        enable_apple_theme: enabled,
        default_theme_mode: mode === 'invalid' ? 'time' : mode,
      })
    }
  })
  it('lets an admin select the local-time default for the classic style', async () => {
    const wrapper = mount(AppleThemeSettingsPanel, {
      props: { modelValue: { enable_apple_theme: false, default_theme_mode: 'light' } },
    })

    await wrapper.get('select#apple-theme-default-mode').setValue('time')

    expect(wrapper.emitted('update:modelValue')?.at(-1)?.[0]).toEqual({
      enable_apple_theme: false,
      default_theme_mode: 'time',
    })
  })

  it('defaults the global theme to enabled and local-time mode', async () => {
    const { appleThemeSettingsPanels } = await import('../settings')
    expect(appleThemeSettingsPanels[0]?.createForm()).toEqual({
      enable_apple_theme: true,
      default_theme_mode: 'time',
    })
  })

  it('uses the custom settings model contract and emits changes', async () => {
    const wrapper = mount(AppleThemeSettingsPanel, {
      props: {
        modelValue: {
          enable_apple_theme: false,
          default_theme_mode: 'auto',
        },
      },
    })

    const toggle = wrapper.get('[role="switch"]')
    expect(toggle.attributes('aria-checked')).toBe('false')
    expect(toggle.attributes('aria-label')).toBe('custom.appleTheme.enableLabel')
    expect(toggle.classes()).toContain('focus-visible:ring-2')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-checked')).toBe('true')

    expect(wrapper.emitted('update:modelValue')?.at(-1)?.[0]).toEqual({
      enable_apple_theme: true,
      default_theme_mode: 'auto',
    })
    expect(wrapper.find('select').exists()).toBe(true)
    expect(wrapper.get('label[for="apple-theme-default-mode"]').attributes('for')).toBe('apple-theme-default-mode')
    expect(wrapper.get('select#apple-theme-default-mode').classes()).toContain('focus-visible:ring-2')
  })
})
