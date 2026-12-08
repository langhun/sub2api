import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import AccountBatchTestActions from '../AccountBatchTestActions.vue'

const { showError, loadDialog } = vi.hoisted(() => ({
  showError: vi.fn(),
  loadDialog: vi.fn(),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError }) }))
vi.mock('../BatchTestDialog.vue', () => loadDialog())

describe('AccountBatchTestActions', () => {
  it('does not pause auto-refresh on a missing dialog chunk and can retry opening', async () => {
    const dialog = defineComponent({
      emits: ['close'],
      setup(_, { emit }) {
        return () => h('button', { role: 'dialog', onClick: () => emit('close', false) })
      },
    })
    loadDialog.mockRejectedValueOnce(new Error('missing dialog chunk')).mockResolvedValue({ default: dialog })
    const wrapper = mount(AccountBatchTestActions, {
      props: { selectedIds: [1], visibleAccounts: [{ id: 1, name: 'Account 1' }] },
      global: { config: { errorHandler: vi.fn() } },
    })
    try {
      await wrapper.get('button').trigger('click')
      await flushPromises()
      expect(wrapper.emitted('open-change')).toBeUndefined()
      expect(showError).toHaveBeenCalledOnce()
      expect(wrapper.get('button').attributes('disabled')).toBeUndefined()

      await wrapper.get('button').trigger('click')
      await flushPromises()
      expect(wrapper.emitted('open-change')).toEqual([[true]])
      await wrapper.get('[role="dialog"]').trigger('click')
      expect(wrapper.emitted('open-change')).toEqual([[true], [false]])
    } finally {
      wrapper.unmount()
    }
  })
})
