import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

import AccountBulkActionsBar from '../AccountBulkActionsBar.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key
  })
}))

describe('AccountBulkActionsBar', () => {
  it('renders additional account actions in the action bar even with no selected rows', () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: {
        selectedIds: [],
        totalResults: 2,
        selectingAll: false,
        allResultsSelected: false
      },
      slots: { 'extra-actions': '<button type="button">Test ungrouped</button>' }
    })

    expect(wrapper.findAll('button').map(button => button.text())).toContain('Test ungrouped')
  })

  it('allows selecting all results before any row is selected', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: {
        selectedIds: [],
        totalResults: 45,
        selectingAll: false,
        allResultsSelected: false
      }
    })

    const button = wrapper.findAll('button').find(item =>
      item.text().includes('admin.accounts.bulkActions.selectAllResults')
    )

    expect(button).toBeDefined()
    await button!.trigger('click')
    expect(wrapper.emitted('select-all-results')).toHaveLength(1)
  })

  it('renders and emits generic custom bulk actions', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: {
        selectedIds: [1],
        totalResults: 45,
        selectingAll: false,
        allResultsSelected: false,
        customActions: [{ id: 'extension-action', labelKey: 'custom.action' }]
      }
    })

    const button = wrapper.findAll('button').find(item =>
      item.text().includes('custom.action')
    )

    expect(button).toBeDefined()
    await button!.trigger('click')
    expect(wrapper.emitted('custom-action')).toEqual([['extension-action']])
  })
})
