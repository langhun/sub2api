import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import VersionBadge from '../VersionBadge.vue'

vi.mock('@/stores', () => ({
  useAuthStore: () => ({ isAdmin: true }),
  useAppStore: () => ({ currentVersion: 'local-preview-with-a-long-version', fetchVersion: vi.fn() }),
}))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/api/admin/system', () => ({
  performUpdate: vi.fn(),
  restartService: vi.fn(),
  getRollbackVersions: vi.fn(),
  rollback: vi.fn(),
}))
vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copied: false, copyToClipboard: vi.fn() }),
}))

describe('VersionBadge', () => {
  it('keeps the panel inside a narrow viewport and returns focus on Escape', async () => {
    const width = vi.spyOn(document.documentElement, 'clientWidth', 'get').mockReturnValue(320)
    const height = vi.spyOn(document.documentElement, 'clientHeight', 'get').mockReturnValue(350)
    const wrapper = mount(VersionBadge, { attachTo: document.body })
    const onEscape = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })
    try {
      const trigger = wrapper.get('button')
      vi.spyOn(trigger.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(82, 50, 92, 30))
      await trigger.trigger('click')
      const panel = document.querySelector<HTMLElement>('[data-glass-popover]')!
      expect(trigger.attributes('aria-expanded')).toBe('true')
      expect(document.activeElement).toBe(panel)
      expect(parseFloat(panel.style.left) + parseFloat(panel.style.width)).toBeLessThanOrEqual(320)

      panel.dispatchEvent(onEscape)
      await wrapper.vm.$nextTick()
      expect(trigger.attributes('aria-expanded')).toBe('false')
      expect(document.activeElement).toBe(trigger.element)
    } finally {
      wrapper.unmount()
      width.mockRestore()
      height.mockRestore()
    }
  })
})
