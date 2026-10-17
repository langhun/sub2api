import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import RegistrationRiskView from '../RegistrationRiskAdminView.vue'

const { list, lock, unlock, searchUser, manualBlock, manualUnblock, showError } = vi.hoisted(() => ({
  list: vi.fn(),
  lock: vi.fn(),
  unlock: vi.fn(),
  searchUser: vi.fn(),
  manualBlock: vi.fn(),
  manualUnblock: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('../admin-api', () => ({
  default: {
    list,
    lock,
    unlock,
    searchUser,
    manualBlockCheckin: manualBlock,
    manualUnblockCheckin: manualUnblock,
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError,
    showSuccess: vi.fn(),
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
      te: (key: string) => !key.endsWith('.future_signal'),
    }),
  }
})

function observation(userID = 44) {
  return {
    user_id: userID,
    email: 'l***@example.com',
    score: 2,
    action: 'observe',
    signals: ['exact_fingerprint_repeat'],
    evidence: [{ signal: 'exact_fingerprint_repeat', detail: 'fingerprint_repeat' }],
    related_accounts: [{ user_id: 43, email: 'duplicate@example.com' }],
    expires_at: '2026-09-24T00:00:00Z',
    payment_unlocked: false,
  }
}

function mountView() {
  return mount(RegistrationRiskView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' },
        Icon: true,
      },
    },
  })
}

describe('admin RegistrationRiskView', () => {
  beforeEach(() => {
    list.mockReset()
    lock.mockReset()
    unlock.mockReset()
    searchUser.mockReset()
    manualBlock.mockReset()
    manualUnblock.mockReset()
    showError.mockReset()
  })

  it('lets an admin find an account, manually block check-in, and see the restriction in the list', async () => {
    list.mockResolvedValueOnce({ items: [] })
      .mockResolvedValueOnce({ items: [{ ...observation(986), action: 'observe', manual_checkin_blocked: true, manual_checkin_reason: '人工复核羊毛账号' }] })
    searchUser.mockResolvedValue({
      user_id: 986,
      email: 'user@example.com',
      manual_checkin_blocked: false,
      manual_checkin_reason: '',
    })
    manualBlock.mockResolvedValue({ user_id: 986, manual_checkin_blocked: true })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('input').setValue('user@example.com')
    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.searchUser')!.trigger('click')
    await flushPromises()
    expect(searchUser).toHaveBeenCalledWith('user@example.com')
    expect(wrapper.text()).toContain('user@example.com')

    await wrapper.find('textarea').setValue('人工复核羊毛账号')
    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.manualCheckinBlock')!.trigger('click')
    await flushPromises()

    expect(manualBlock).toHaveBeenCalledWith(986, '人工复核羊毛账号')
    expect(wrapper.text()).toContain('admin.registrationRisk.manualCheckinBlocked')
    expect(wrapper.text()).toContain('人工复核羊毛账号')
  })

  it('renders localized signals and descriptive evidence', async () => {
    list.mockResolvedValue({
      items: [{
        user_id: 42,
        email: 'u***@example.com',
        score: 5,
        action: 'high',
        signals: ['exact_fingerprint_repeat', 'future_signal'],
        evidence: [
          { signal: 'exact_fingerprint_repeat', detail: 'fingerprint_repeat' },
          { signal: 'future_signal', detail: 'unknown' },
        ],
        related_accounts: [{ user_id: 43, email: 'duplicate@example.com' }],
        expires_at: null,
        payment_unlocked: false,
      }],
    })

    const wrapper = mount(RegistrationRiskView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          BaseDialog: true,
          Icon: true,
        },
      },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('admin.registrationRisk.signalLabels.exact_fingerprint_repeat')
    expect(wrapper.text()).toContain('future_signal')
    expect(wrapper.text()).toContain('admin.registrationRisk.evidenceDetails.fingerprint_repeat')
    expect(wrapper.text()).toContain('admin.registrationRisk.evidenceDetails.unknown')
    expect(wrapper.text()).toContain('duplicate@example.com')
  })

  it('supports older responses without evidence', async () => {
    list.mockResolvedValue({
      items: [{
        user_id: 43,
        email: 'o***@example.com',
        score: 2,
        action: 'medium',
        signals: [],
        expires_at: null,
        payment_unlocked: false,
      }],
    })

    const wrapper = mount(RegistrationRiskView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          BaseDialog: true,
          Icon: true,
        },
      },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('admin.registrationRisk.noEvidence')
  })

  it('shows low-score signal records as observation and offers lock and allow actions', async () => {
    list.mockResolvedValue({
      items: [{
        user_id: 44,
        email: 'l***@example.com',
        score: 2,
        action: 'observe',
        signals: ['exact_fingerprint_repeat'],
        evidence: [{ signal: 'exact_fingerprint_repeat', detail: 'fingerprint_repeat' }],
        expires_at: '2026-09-24T00:00:00Z',
        payment_unlocked: false,
      }],
    })

    const wrapper = mount(RegistrationRiskView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          BaseDialog: true,
          Icon: true,
        },
      },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('admin.registrationRisk.observe')
    expect(wrapper.text()).toContain('admin.registrationRisk.lock')
    expect(wrapper.text()).toContain('admin.registrationRisk.unlock')
  })

  it('shows event-only evidence and separate check-in correlations without general risk actions', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(51),
        email: 'event@example.com',
        profile_present: false,
        event_only: true,
        event_sources: ['fingerprint_repeat', 'fingerprint_associated_account', 'network_ua_cluster'],
        event_counts: { fingerprint_repeats: 2, cluster_registrations: 1, checkin_pair_days: 0 },
        last_event_at: '2026-10-16T10:00:00Z',
        related_accounts: [{ user_id: 52, email: 'related@example.com', signal_types: ['exact_fingerprint', 'network_ua_cluster'] }],
        checkin_correlations: [{
          user_id: 54,
          email: 'checkin-related@example.com',
          relation: 'shared_checkin_ip_ua',
          shared_days: 4,
          latest_shared_at: '2026-10-14T10:00:00Z',
        }],
      }],
    })
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('admin.registrationRisk.eventOnly')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventCounts.fingerprintRepeats')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventCounts.clusterRegistrations')
    expect(wrapper.text()).toContain('admin.registrationRisk.lastEvent')
    expect(wrapper.text()).toContain('admin.registrationRisk.evidenceSources')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventSources.fingerprint_repeat')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventSources.fingerprint_associated_account')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventSources.network_ua_cluster')
    expect(wrapper.text()).not.toContain('fingerprint_repeat, network_ua_cluster')
    expect(wrapper.text()).toContain('related@example.com')
    expect(wrapper.text()).toContain('admin.registrationRisk.relatedAccountSignalTypes.exact_fingerprint')
    expect(wrapper.text()).toContain('admin.registrationRisk.relatedAccountSignalTypes.network_ua_cluster')
    expect(wrapper.text()).toContain('admin.registrationRisk.checkinCorrelations')
    expect(wrapper.text()).toContain('checkin-related@example.com')
    expect(wrapper.text()).toContain('admin.registrationRisk.relationExplanations.shared_checkin_ip_ua')
    expect(wrapper.text()).toContain('admin.registrationRisk.sharedDays')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventOnlyWriteDisabled')
    expect(wrapper.text()).not.toContain('192.0.2.')
    expect(wrapper.find('tbody tr').findAll('button').some(button => button.text().includes('admin.registrationRisk.lock'))).toBe(false)
    expect(wrapper.find('tbody tr').findAll('button').some(button => button.text().includes('admin.registrationRisk.unlock'))).toBe(false)
    expect(wrapper.find('tbody tr').findAll('button').some(button => button.text().includes('admin.registrationRisk.reviewCheckin'))).toBe(true)

  })

  it('keeps ordinary manual search limited to the search API contract', async () => {
    searchUser.mockResolvedValue({
      user_id: 51,
      email: 'event@example.com',
      manual_checkin_blocked: false,
      manual_checkin_reason: '',
    })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('input').setValue('event@example.com')
    await wrapper.findAll('button').find(button => button.text().includes('admin.registrationRisk.searchUser'))!.trigger('click')
    await flushPromises()

    expect(searchUser).toHaveBeenCalledWith('event@example.com')
    expect(wrapper.find('section').text()).toContain('event@example.com')
    expect(wrapper.find('section').text()).not.toContain('admin.registrationRisk.eventOnly')
    expect(wrapper.find('section').text()).not.toContain('admin.registrationRisk.eventCounts')
  })

  it('identifies the account in lock and allow confirmation dialogs', async () => {
    list.mockResolvedValue({ items: [{ ...observation(53), email: 'review@example.com' }] })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('tbody tr').findAll('button')[0].trigger('click')
    expect(wrapper.text()).toContain('#53')
    expect(wrapper.text()).toContain('review@example.com')
    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.cancel')!.trigger('click')

    await wrapper.find('tbody tr').findAll('button')[1].trigger('click')
    expect(wrapper.text()).toContain('#53')
    expect(wrapper.text()).toContain('review@example.com')
  })

  it('opens manual check-in review from an event-only row and confirms before blocking', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(55),
        email: 'event-row@example.com',
        event_only: true,
        event_sources: ['shared_checkin_ip_ua'],
        event_counts: { fingerprint_repeats: 0, cluster_registrations: 0, checkin_pair_days: 6 },
        last_event_at: '2026-10-16T10:00:00Z',
      }],
    })
    manualBlock.mockResolvedValue({ user_id: 55, manual_checkin_blocked: true })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.findAll('button').find(button => button.text().includes('admin.registrationRisk.reviewCheckin'))!.trigger('click')
    expect(wrapper.text()).toContain('event-row@example.com')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventOnly')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventSources.shared_checkin_ip_ua')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventCounts.checkinPairDays: 6')
    expect(searchUser).not.toHaveBeenCalled()

    await wrapper.find('textarea').setValue('根据事件线索人工复核后限制签到')
    await wrapper.findAll('button').find(button => button.text().includes('admin.registrationRisk.manualCheckinBlock'))!.trigger('click')
    expect(wrapper.text()).toContain('admin.registrationRisk.manualCheckinConfirmHint')
    expect(manualBlock).not.toHaveBeenCalled()
    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.confirm')!.trigger('click')
    await flushPromises()

    expect(manualBlock).toHaveBeenCalledWith(55, '根据事件线索人工复核后限制签到')
  })

  it('paginates observations without duplicating rows when the list changes', async () => {
    list.mockResolvedValueOnce({ items: [observation(44), observation(43)], has_more: true })
      .mockResolvedValueOnce({ items: [observation(43), observation(42)], has_more: true })
      .mockResolvedValueOnce({ items: [], has_more: false })
    const wrapper = mountView()
    const more = () => wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.loadMore')!
    await flushPromises()
    await more().trigger('click')
    await flushPromises()
    expect(list).toHaveBeenNthCalledWith(2, 100, 2)
    expect(wrapper.findAll('tbody tr')).toHaveLength(3)
    await more().trigger('click')
    await flushPromises()
    expect(list).toHaveBeenNthCalledWith(3, 100, 4)
    expect(more()).toBeUndefined()
  })

  it('preserves observations and retries the same page after a loading failure', async () => {
    list.mockResolvedValueOnce({ items: [observation()], has_more: true })
      .mockRejectedValueOnce(new Error('List unavailable'))
      .mockResolvedValueOnce({ items: [observation(43)], has_more: false })
    const wrapper = mountView()
    const more = () => wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.loadMore')!
    await flushPromises()
    await more().trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('List unavailable')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    await more().trigger('click')
    await flushPromises()
    expect(list).toHaveBeenNthCalledWith(3, 100, 1)
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
    expect(wrapper.text()).not.toContain('List unavailable')
  })

  it('requires a reason and keeps a failed lock open for retry', async () => {
    list.mockResolvedValueOnce({ items: [observation()] })
      .mockResolvedValueOnce({ items: [{ ...observation(), action: 'manual_lock' }] })
    lock.mockRejectedValueOnce(new Error('Audit unavailable')).mockResolvedValueOnce({})
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('tbody tr').findAll('button')[0].trigger('click')
    const confirm = () => wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.confirm')!
    await confirm().trigger('click')
    expect(lock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('admin.registrationRisk.reasonRequired')
    await wrapper.find('textarea').setValue(' reviewed duplicate ')
    await confirm().trigger('click')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('Audit unavailable')
    expect(wrapper.find('textarea').exists()).toBe(true)
    expect(wrapper.find('tbody tr').text()).toContain('admin.registrationRisk.observe')
    await confirm().trigger('click')
    await flushPromises()
    expect(lock).toHaveBeenLastCalledWith(44, 'reviewed duplicate')
    expect(wrapper.find('textarea').exists()).toBe(false)
    expect(wrapper.find('tbody tr').text()).toContain('admin.registrationRisk.manualLock')
    expect(wrapper.find('tbody tr').findAll('button')).toHaveLength(1)
  })

  it('allows an observation directly without first locking the account', async () => {
    list.mockResolvedValueOnce({ items: [observation()] })
      .mockResolvedValueOnce({ items: [{ ...observation(), action: 'manual_unlock' }] })
    unlock.mockResolvedValue({})
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('tbody tr').findAll('button')[1].trigger('click')
    await wrapper.find('textarea').setValue('verified legitimate customer')
    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.confirm')!.trigger('click')
    await flushPromises()
    expect(unlock).toHaveBeenCalledWith(44, 'verified legitimate customer')
    expect(lock).not.toHaveBeenCalled()
    expect(wrapper.find('tbody tr').text()).toContain('admin.registrationRisk.manualUnlock')
  })
})
