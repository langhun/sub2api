import { describe, expect, it, vi } from 'vitest'
import { createAccountPageExtensionRuntime } from '../registry'

describe('generic account page extension runtime', () => {
  it('dispatches cell props, events, lifecycle hooks, and bulk actions without feature knowledge', async () => {
    const onLoad = vi.fn()
    const onCellAction = vi.fn()
    const onBulkAction = vi.fn()
    const runtime = createAccountPageExtensionRuntime([
      {
        id: 'sample',
        lifecycle: { onListLoad: onLoad },
        cellProps: (_slot, row) => ({ rowId: row.id }),
        cellEvents: { refresh: (_row) => onCellAction() },
        bulkActions: [{ id: 'refresh-selected', labelKey: 'sample.refresh', run: ids => onBulkAction(ids) }]
      }
    ])

    expect(runtime.cellProps('sample', 'rate', { id: 12 })).toEqual({ rowId: 12 })
    await runtime.dispatchCellEvent('sample', 'refresh', { id: 12 })
    await runtime.runLifecycle('onListLoad')
    await runtime.dispatchBulkAction('refresh-selected', [12, 13])

    expect(onCellAction).toHaveBeenCalledOnce()
    expect(onLoad).toHaveBeenCalledOnce()
    expect(onBulkAction).toHaveBeenCalledWith([12, 13])
    expect(runtime.bulkActions).toEqual([{ id: 'refresh-selected', labelKey: 'sample.refresh' }])
  })
})
