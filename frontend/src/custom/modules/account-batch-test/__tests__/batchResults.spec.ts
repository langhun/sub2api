import { describe, expect, it } from 'vitest'
import { createBatchResults } from '../batchResults'

describe('batch results', () => {
  it('tracks results across pages and retries only failures and unfinished accounts after stopping', () => {
    const targets = [1, 2, 3, 4, 5].map(id => ({ id, name: `Account ${id}` }))
    const results = createBatchResults(targets)
    expect(results.begin(false)).toEqual(targets)
    results.markRunning(1)
    results.markFinished(targets[0], { status: 'success', model: 'model', message: 'OK' })
    results.markRunning(3)
    results.markFinished(targets[2], { status: 'failed', code: '429', message: 'Rate limited' })
    results.markRunning(2)
    results.markFinished(targets[1], { status: 'failed', code: '401', message: 'Unauthorized' })
    results.markRunning(4)
    results.stop()

    expect(results.counts.value).toEqual({ all: 5, finished: 3, success: 1, failed: 2, skipped: 2, '401': 1, '429': 1 })
    expect(results.page('all', 2, 2).map(({ id, status }) => [id, status])).toEqual([[3, 'failed'], [4, 'skipped']])
    expect(results.page('401', 1, 2).map(row => row.id)).toEqual([2])

    expect(results.begin(true).map(target => target.id)).toEqual([2, 3, 4, 5])
    expect(results.counts.value).toEqual({ all: 5, finished: 1, success: 1, failed: 0, skipped: 0, '401': 0, '429': 0 })
    expect(results.page('all', 1, 2).map(({ status }) => status)).toEqual(['success', 'pending'])
    expect(results.page('failed', 1, 50)).toEqual([])
  })
})
