import { describe, expect, it } from 'vitest'
import { createBatchResults } from '../batchResults'

describe('batch results', () => {
  it('tracks results across pages and retries only failures and unfinished accounts after stopping', () => {
    const targets = [1, 2, 3, 4, 5].map(id => ({ id, name: `Account ${id}` }))
    const results = createBatchResults(targets)
    expect(results.begin(false)).toEqual(targets)
    results.markReading(1)
    results.markTesting(1, 'model')
    results.markFinished(targets[0], { status: 'success', model: 'model' })
    results.markReading(3)
    results.markFinished(targets[2], { status: 'failed', code: 'rateLimited', phase: 'test' })
    results.markReading(2)
    results.markFinished(targets[1], { status: 'failed', code: 'invalidAccount', phase: 'models' })
    results.markReading(4)
    results.stop()

    expect(results.counts.value).toMatchObject({ all: 5, finished: 3, success: 1, failed: 2, skipped: 2, invalidAccount: 1, rateLimited: 1 })
    expect(results.page('all', 2, 2).map(({ id, status }) => [id, status])).toEqual([[3, 'failed'], [4, 'skipped']])
    expect(results.page('invalidAccount', 1, 2).map(row => row.id)).toEqual([2])
    expect(results.page('skipped', 1, 2).map(row => row.id)).toEqual([4, 5])

    expect(results.begin(true).map(target => target.id)).toEqual([2, 3, 4, 5])
    expect(results.counts.value).toMatchObject({ all: 5, finished: 1, success: 1, failed: 0, skipped: 0, invalidAccount: 0, rateLimited: 0 })
    expect(results.page('all', 1, 2).map(({ status }) => status)).toEqual(['success', 'pending'])
    expect(results.page('failed', 1, 50)).toEqual([])
  })
})
