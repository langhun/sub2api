import { describe, expect, it } from 'vitest'
import { mergeCustomAdminLocale, mergeCustomLocale } from '../locales'

describe('custom locale overlay', () => {
  it('deeply merges navigation fragments without replacing upstream siblings', () => {
    const base = {
      nav: { dashboard: 'Dashboard' },
      common: { retry: 'Retry' },
    }

    const merged = mergeCustomLocale(base, 'en')

    expect(merged.nav).toMatchObject({
      dashboard: 'Dashboard',
      checkin: 'Check-in',
    })
    expect(merged.common).toEqual({ retry: 'Retry', loadMore: 'Load more' })
    expect(base.nav).toEqual({ dashboard: 'Dashboard' })
  })
})

describe('custom admin locale overlay', () => {
  it.each(['en', 'zh'] as const)('provides the billing probe copy for %s while preserving upstream siblings', (locale) => {
    const merged = mergeCustomAdminLocale({
      accounts: { columns: { name: 'account' }, bulkEdit: { submit: 'submit' } },
      settings: { tabs: { general: 'general' } },
    }, locale)
    expect(merged).toMatchObject({
      accounts: {
        columns: { name: 'account', upstreamBillingRate: expect.any(String) },
        upstreamBilling: { manualProbe: expect.any(String) },
        bulkEdit: { submit: 'submit', rateSyncConflict: expect.stringContaining('{count}') },
      },
      settings: {
        tabs: { general: 'general' },
        upstreamBillingProbe: {
          title: locale === 'zh' ? '上游倍率自动探测' : 'Upstream Rate Auto Detection',
        },
      },
    })
  })

  it('deeply merges custom fragments without replacing upstream siblings', () => {
    const base = {
      settings: {
        tabs: { general: 'General' },
        features: { channelMonitor: 'Channel Monitor' },
      },
      audit: { title: 'Audit Logs' },
      redeem: { types: { balance: 'Balance' } },
    }

    const merged = mergeCustomAdminLocale(base, 'en')

    expect(merged.settings.tabs).toMatchObject({
      general: 'General',
      balanceFeatures: 'Balance Features',
    })
    expect(merged.settings.features).toEqual({ channelMonitor: 'Channel Monitor' })
    expect(merged.audit).toMatchObject({
      title: 'Audit Logs',
		actionSegments: { checkin: 'Check-in' },
    })
    expect(merged.settings.balanceFeatures).toMatchObject({
      checkinTitle: 'Check-in Settings',
    })
    expect(merged.supportTickets).toMatchObject({
      title: 'Support tickets',
      internalNote: 'Internal note',
    })
    expect(merged).not.toHaveProperty('admin.supportTickets')
    expect(merged).toMatchObject({
      redeem: {
        types: {
          balance: 'Balance',
          checkin: 'Check-in',
          checkin_luck: 'Lucky check-in',
          checkin_blindbox: 'Blind box check-in',
        },
      },
    })
    expect(merged).not.toHaveProperty('resources.redeem')
    expect(base.settings.tabs).toEqual({ general: 'General' })
  })

  it('mounts OpenAI RT labels at the admin namespace root', async () => {
    const { default: enAdmin } = await import('@/i18n/locales/en/admin')
    const { default: zhAdmin } = await import('@/i18n/locales/zh/admin')

    expect(enAdmin.openaiRt.title).toBe('OpenAI refresh token')
    expect(zhAdmin.openaiRt.title).toBe('OpenAI 刷新令牌')
    expect(enAdmin).not.toHaveProperty('admin')
    expect(zhAdmin).not.toHaveProperty('admin')
  })

  it('mounts check-in access labels at the admin namespace root', async () => {
    const { default: enAdmin } = await import('@/i18n/locales/en/admin')
    const { default: zhAdmin } = await import('@/i18n/locales/zh/admin')

    expect(enAdmin.checkinUserAccess.menuAction).toBe('Check-in access')
    expect(zhAdmin.checkinUserAccess.menuAction).toBe('签到权限')
    expect(enAdmin).not.toHaveProperty('admin')
    expect(zhAdmin).not.toHaveProperty('admin')
  })
})
