import { beforeEach, describe, expect, it, vi } from 'vitest'

const { probeUpstreamBilling } = vi.hoisted(() => ({ probeUpstreamBilling: vi.fn() }))
vi.mock('../api', () => ({ probeUpstreamBilling }))

import {
  customAccountCellExtensions,
  customAccountFormExtensions,
  customAccountSortExtensions,
  normalizeUpstreamBillingAccountPayload
} from '../accountExtension'
import { loadCustomAccountFormValues } from '@/custom/registry'

describe('upstream billing probe account Overlay', () => {
  beforeEach(() => probeUpstreamBilling.mockReset())

  it('registers generic form, cell and sort extensions', () => {
    expect(customAccountFormExtensions.map(extension => extension.id)).toContain('upstream-billing-probe')
    expect(customAccountCellExtensions.map(extension => extension.id)).toContain('upstream-billing-probe')
    expect(customAccountSortExtensions.map(extension => extension.key)).toContain('upstream_billing_rate')
  })

  it('normalizes disabled probing without enabling rate synchronization', () => {
    expect(normalizeUpstreamBillingAccountPayload({ name: 'account' }, {
      autoProbeEnabled: false,
      syncRateEnabled: false
    })).toEqual({
      name: 'account',
      upstream_billing_probe_enabled: false,
      upstream_billing_rate_sync_enabled: false
    })
  })

  it('preserves rate synchronization when both switches are enabled', () => {
    expect(normalizeUpstreamBillingAccountPayload({}, {
      autoProbeEnabled: true,
      syncRateEnabled: true
    })).toEqual({
      upstream_billing_probe_enabled: true,
      upstream_billing_rate_sync_enabled: true
    })
  })

  it('enables upstream probing when group sync is selected', () => {
    expect(normalizeUpstreamBillingAccountPayload({ type: 'apikey' }, {
      autoProbeEnabled: false,
      syncRateEnabled: false,
      groupSyncEnabled: true,
      bulkEnabled: false,
      bulkMode: 'enabled'
    }, 'create')).toMatchObject({
      upstream_billing_probe_enabled: true,
      upstream_billing_group_sync_enabled: true
    })
  })

  it('declares the manual multiplier field managed only while rate sync is enabled', () => {
    const managesField = customAccountFormExtensions[0].managesField!
    expect(managesField('rate_multiplier', 'edit', { syncRateEnabled: true })).toBe(true)
    expect(managesField('rate_multiplier', 'edit', { syncRateEnabled: false })).toBe(false)
    expect(managesField('rate_multiplier', 'bulk', { syncRateEnabled: true })).toBe(false)
  })

  it('loads persisted switches into the generic account form state', () => {
    const values = loadCustomAccountFormValues({
      id: 7,
      type: 'apikey',
      extra: {
        upstream_billing_probe_enabled: true,
        upstream_billing_rate_sync_enabled: true,
        upstream_billing_group_sync_enabled: true
      }
    } as never, 'edit', {})

    expect(values['upstream-billing-probe']).toEqual({
      autoProbeEnabled: true,
      syncRateEnabled: true,
      groupSyncEnabled: true,
      bulkEnabled: false,
      bulkMode: 'enabled'
    })
  })

  it('owns the post-create probe and only probes opted-in API-key accounts', async () => {
    const extension = customAccountFormExtensions[0]
    probeUpstreamBilling.mockRejectedValueOnce(new Error('probe unavailable'))

    await expect(extension.afterCreate?.(
      { id: 91, type: 'apikey' } as never,
      { type: 'apikey', upstream_billing_probe_enabled: true },
      {}
    )).resolves.toEqual({ warningKey: 'admin.accounts.upstreamBilling.probeFailed' })
    expect(probeUpstreamBilling).toHaveBeenCalledWith(91)

    await extension.afterCreate?.(
      { id: 92, type: 'oauth' } as never,
      { type: 'oauth', upstream_billing_probe_enabled: true },
      {}
    )
    expect(probeUpstreamBilling).toHaveBeenCalledTimes(1)
  })

  it('cleans module-owned settings from API-key extra without touching other account types', () => {
    const normalizeExtra = customAccountFormExtensions[0].normalizeExtra!
    const extra = { upstream_billing_probe_enabled: true, upstream_billing_rate_sync_enabled: true, keep: 1 }

    expect(normalizeExtra({ id: 1, type: 'apikey' } as never, 'edit', extra, {})).toEqual({ keep: 1 })
    expect(normalizeExtra({ id: 1, type: 'oauth' } as never, 'edit', extra, {})).toEqual(extra)
  })
})
