import { describe, expect, it } from 'vitest'
import blindboxTemplate from '../components/BlindboxPrizePoolCard.vue?raw'
import deliveryTemplate from '../components/RewardDeliveryOpsPanel.vue?raw'

describe('activity admin modal viewport constraints', () => {
  it.each([
    ['blindbox prize editor', blindboxTemplate],
    ['reward compensation', deliveryTemplate],
  ])('uses the shared teleported dialog for the %s modal', (_name, template) => {
    expect(template).toContain('import BaseDialog from')
    expect(template).toContain('<BaseDialog')
    expect(template).toContain(':close-on-click-outside="true"')
    expect(template).toContain('@close=')
    expect(template).not.toContain('fixed inset-0 z-50')
    expect(template).not.toContain('<div class="card mx-4')
  })
})
