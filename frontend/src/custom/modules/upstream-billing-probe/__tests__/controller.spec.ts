import { describe, expect, it } from 'vitest'
import { areUpstreamBillingAccountIDsInSameOrder } from '../controller'

describe('upstream billing account controller helpers', () => {
  it('only reconciles the account list when IDs or their visible order changed', () => {
    expect(areUpstreamBillingAccountIDsInSameOrder([3, 8], [3, 8])).toBe(true)
    expect(areUpstreamBillingAccountIDsInSameOrder([3, 8], [8, 3])).toBe(false)
    expect(areUpstreamBillingAccountIDsInSameOrder([3], [3, 8])).toBe(false)
  })
})
