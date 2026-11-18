import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'

import RegistrationRiskView from '../RegistrationRiskAdminView.vue'

const { list, listGroups, groupActions, lock, unlock, searchUser, manualBlock, manualUnblock, showError } = vi.hoisted(() => ({
  list: vi.fn(),
  listGroups: vi.fn(),
  groupActions: vi.fn(),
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
    listGroups,
    groupActions,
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

function mountView(attachTo?: Element) {
  return mount(RegistrationRiskView, {
    attachTo,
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
  enableAutoUnmount(afterEach)

  beforeEach(() => {
    list.mockReset()
    list.mockResolvedValue({ items: [] })
    listGroups.mockReset()
    listGroups.mockImplementation(async (_limit = 25, offset = 0) => {
      const response = await list(100, offset)
      const items = response.items || []
      const groups = items.map((item: any) => ({
        group_id: `test-${item.user_id}`,
        members: [item],
        evidence: [],
        member_count: 1,
        partial: false,
        strongest_category: 'none',
      }))
      return { groups, has_more: Boolean(response.has_more), partial: false, snapshot_at: '' }
    })
    groupActions.mockReset().mockResolvedValue({ results: [] })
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

    await wrapper.find('[data-test="risk-view-manual"]').trigger('click')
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
    await wrapper.find('[data-test="risk-view-queue"]').trigger('click')
    expect(wrapper.find('[data-risk-row="986"]').text()).toContain('admin.registrationRisk.manualCheckinBlocked')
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

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-details-42"]').trigger('click')
    expect(wrapper.text()).toContain('admin.registrationRisk.signalLabels.exact_fingerprint_repeat')
    expect(wrapper.text()).toContain('future_signal')
    expect(wrapper.text()).toContain('admin.registrationRisk.evidenceDetails.fingerprint_repeat')
    expect(wrapper.text()).toContain('admin.registrationRisk.evidenceDetails.unknown')
    expect(wrapper.text()).toContain('duplicate@example.com')
  })

  it('renders associated accounts once and requires explicit scoped confirmation for group actions', async () => {
    listGroups.mockResolvedValueOnce({
      groups: [{
        group_id: 'opaque-group',
        member_count: 2,
        partial: false,
        strongest_category: 'exact',
        members: [observation(201), observation(202)],
        evidence: [{
          source_user_id: 201,
          target_user_id: 202,
          type: 'exact_fingerprint',
          category: 'exact',
          observation: 'same technical marker',
          caveat: 'not proof of identity',
        }],
      }],
      has_more: false,
      partial: false,
      snapshot_at: '2026-11-13T09:00:00Z',
    })
    groupActions.mockResolvedValueOnce({
      results: [{ user_id: 201, ok: true }, { user_id: 202, ok: false, error: 'failed' }],
    })
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.findAll('[data-risk-row="201"]')).toHaveLength(1)
    expect(wrapper.findAll('[data-risk-row="202"]')).toHaveLength(1)
    expect(wrapper.text()).toContain('admin.registrationRisk.evidenceText.exact_fingerprint.observation')

    await wrapper.find('[data-risk-row="201"] input[type="checkbox"]').setValue(true)
    await wrapper.find('[data-risk-row="202"] input[type="checkbox"]').setValue(true)
    await wrapper.find('input[type="checkbox"][value="lock"]').setValue(true)
    await wrapper.find('[data-risk-group="opaque-group"] textarea').setValue('reviewed shared evidence')
    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.reviewGroupAction')!.trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="risk-group-confirm"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('#201')
    expect(wrapper.text()).toContain('#202')
    await wrapper.find('[data-test="risk-group-confirm"]').trigger('click')
    await flushPromises()
    expect(groupActions).toHaveBeenCalledWith(expect.objectContaining({
      group_id: 'opaque-group',
      user_ids: [201, 202],
      actions: ['lock'],
      reason: 'reviewed shared evidence',
    }))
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

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-details-43"]').trigger('click')
    expect(wrapper.text()).toContain('admin.registrationRisk.noEvidence')
  })

  it('renders singleton groups when the API omits empty evidence arrays', async () => {
    listGroups.mockResolvedValueOnce({
      groups: [{
        group_id: 'singleton-group',
        member_count: 1,
        partial: false,
        strongest_category: 'none',
        members: [observation(45)],
        evidence: null,
      }],
      has_more: false,
      partial: false,
      snapshot_at: '',
    } as any)

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-risk-group="singleton-group"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('admin.registrationRisk.singletonGroup')
  })

  it('keeps the queue compact and offers lock and allow actions inside account evidence', async () => {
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

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('admin.registrationRisk.observe')
    expect(wrapper.find('[data-test="risk-details-44"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="risk-lock-44"]').exists()).toBe(true)
    await wrapper.find('[data-test="risk-details-44"]').trigger('click')
    expect(wrapper.find('[data-test="risk-lock-detail-44"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="risk-allow-detail-44"]').exists()).toBe(true)
  })

  it('shows event-only evidence and separate check-in correlations without general risk actions', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(51),
        email: 'event@example.com',
        profile_present: false,
        event_only: true,
        signals: [],
        evidence: [],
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

    await wrapper.find('[data-test="risk-details-51"]').trigger('click')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventOnly')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventCounts.fingerprintRepeats')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventCounts.clusterRegistrations')
    expect(wrapper.text()).toContain('admin.registrationRisk.lastEvent')
    expect(wrapper.text()).toContain('admin.registrationRisk.observedSources')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventSources.fingerprint_repeat')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventSources.fingerprint_associated_account')
    expect(wrapper.text()).toContain('admin.registrationRisk.eventSourceShort.network_ua_cluster')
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
    const detail = wrapper.find('[data-testid="risk-detail-panel"]')
    expect(detail.find('[data-test="risk-lock-detail-51"]').exists()).toBe(false)
    expect(detail.find('[data-test="risk-allow-detail-51"]').exists()).toBe(false)
    expect(detail.find('[data-test="risk-review-checkin-detail-51"]').exists()).toBe(true)

  })

  it('localizes event sources in the compact queue before details are opened', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(57),
        event_only: true,
        profile_present: false,
        signals: [],
        event_sources: ['network_ua_cluster'],
        event_counts: { fingerprint_repeats: 0, cluster_registrations: 3, checkin_pair_days: 0 },
      }],
    })
    const wrapper = mountView()
    await flushPromises()

    const row = wrapper.find('[data-risk-row="57"]')
    expect(row.text()).toContain('admin.registrationRisk.eventSourceShort.network_ua_cluster')
    expect(row.text()).not.toContain('admin.registrationRisk.signalLabels.network_ua_cluster')
  })

  it('localizes event source fallbacks on profile rows too', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(571),
        signals: [],
        event_sources: ['network_ua_cluster'],
      }],
    })
    const wrapper = mountView()
    await flushPromises()

    const row = wrapper.find('[data-risk-row="571"]')
    expect(row.text()).toContain('admin.registrationRisk.eventSourceShort.network_ua_cluster')
    expect(row.text()).not.toContain('admin.registrationRisk.signalLabels.network_ua_cluster')
  })

  it('opens the snapshot caveat from the keyboard-focused help trigger', async () => {
    const wrapper = mountView(document.body)
    await flushPromises()

    const trigger = wrapper.find('[data-test="risk-snapshot-help"]')
    expect(trigger.exists()).toBe(true)
    expect(trigger.attributes('aria-label')).toBe('admin.registrationRisk.snapshotCaveat')
    expect(trigger.find('button').exists()).toBe(false)
    await trigger.trigger('focus')
    await flushPromises()

    expect(trigger.attributes('aria-describedby')).toBeTruthy()
    const tooltip = [...document.body.querySelectorAll<HTMLElement>('[role="tooltip"]')]
      .find(element => element.style.display !== 'none')
    expect(tooltip?.textContent).toContain('admin.registrationRisk.snapshotCaveat')
    expect(tooltip?.style.display).not.toBe('none')
    wrapper.unmount()
  })

  it('filters only actionable profile rows and keeps page offsets independent of the filter', async () => {
    list.mockResolvedValueOnce({
      items: [
        { ...observation(70), action: 'observe' },
        {
          ...observation(71),
          event_only: true,
          profile_present: false,
          action: 'observe',
          manual_checkin_blocked: false,
          event_sources: ['network_ua_cluster'],
        },
      ],
      has_more: true,
    }).mockResolvedValueOnce({
      items: [
        { ...observation(72), action: 'manual_lock' },
        { ...observation(73), action: 'observe', manual_checkin_blocked: true },
      ],
      has_more: false,
    })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-filter-pending"]').setValue(true)
    expect(wrapper.find('[data-risk-row="70"]').exists()).toBe(false)
    expect(wrapper.find('[data-risk-row="71"]').exists()).toBe(true)

    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.loadMore')!.trigger('click')
    await flushPromises()

    expect(list).toHaveBeenNthCalledWith(2, 100, 2)
    expect(wrapper.find('[data-risk-row="72"]').exists()).toBe(true)
    expect(wrapper.find('[data-risk-row="73"]').exists()).toBe(true)
    expect(wrapper.find('[data-risk-row="70"]').exists()).toBe(false)
    expect(wrapper.find('[data-risk-row="71"]').exists()).toBe(true)
  })

  it('shows the completed empty-filter message only after the final page', async () => {
    list.mockResolvedValueOnce({ items: [observation(74)], has_more: true })
      .mockResolvedValueOnce({ items: [observation(75)], has_more: false })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-filter-pending"]').setValue(true)
    expect(wrapper.text()).toContain('admin.registrationRisk.filterEmptyPage')
    expect(wrapper.text()).not.toContain('admin.registrationRisk.filterEmptyComplete')

    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.loadMore')!.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('admin.registrationRisk.filterEmptyComplete')
  })

  it('shows the full check-in correlation rule in the manual review context disclosure', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(76),
        event_only: true,
        profile_present: false,
        checkin_correlations: [{
          user_id: 77,
          email: 'related@example.com',
          relation: 'shared_checkin_ip_ua',
          shared_days: 4,
          latest_shared_at: null,
        }],
      }],
    })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-details-76"]').trigger('click')
    await wrapper.find('[data-test="risk-review-checkin-detail-76"]').trigger('click')
    await flushPromises()

    const reviewContext = wrapper.find('[data-testid="manual-checkin-view"]').findAll('details')
    expect(reviewContext).toHaveLength(1)
    expect(reviewContext[0].text()).toContain('admin.registrationRisk.ruleDetails')
    expect(reviewContext[0].text()).toContain('admin.registrationRisk.relationExplanations.shared_checkin_ip_ua')
  })

  it('shows high-risk account status once inside its association group', async () => {
    list.mockResolvedValue({
      items: [{ ...observation(78), action: 'high' }],
    })
    const wrapper = mountView()
    await flushPromises()

    const rows = wrapper.findAll('[data-risk-row="78"]')
    expect(rows).toHaveLength(1)
    expect(rows[0].text()).toContain('admin.registrationRisk.high')
  })

  it('does not infer payment state for event-only observations', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(572),
        event_only: true,
        profile_present: false,
        signals: [],
        event_sources: ['network_ua_cluster'],
      }],
    })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('[data-test="risk-details-572"]').trigger('click')

    expect(wrapper.text()).not.toContain('admin.registrationRisk.paymentStatus')
    expect(wrapper.text()).not.toContain('admin.registrationRisk.paymentLocked')
  })

  it('does not show profile score or expiry for event-only details', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(573),
        event_only: true,
        profile_present: false,
        score: 0,
        expires_at: null,
        signals: [],
        evidence: [],
        event_sources: ['network_ua_cluster'],
      }],
    })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('[data-test="risk-details-573"]').trigger('click')

    const panel = wrapper.find('[data-testid="risk-detail-panel"]')
    expect(panel.text()).not.toContain('admin.registrationRisk.score')
    expect(panel.text()).not.toContain('admin.registrationRisk.expires')
    expect(panel.text()).toContain('admin.registrationRisk.eventOnlyWriteDisabled')
  })

  it('does not present an initial list error as an empty queue', async () => {
    list.mockRejectedValueOnce(new Error('List unavailable'))
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('List unavailable')
    expect(wrapper.text()).not.toContain('admin.registrationRisk.empty')
    expect(wrapper.find('[data-test="risk-retry-empty"]').exists()).toBe(true)
    expect(wrapper.find('[data-risk-row="44"]').exists()).toBe(false)
  })

  it('shows policy restrictions separately from payment and check-in status', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(58),
        action: 'manual_lock',
        manual_checkin_blocked: false,
        payment_unlocked: false,
      }],
    })
    const wrapper = mountView()
    await flushPromises()

    const row = wrapper.find('[data-risk-row="58"]')
    expect(row.text()).toContain('admin.registrationRisk.riskPolicyActionRecord')
    expect(row.text()).not.toContain('admin.registrationRisk.noRestrictionInSnapshot')
  })

  it('keeps expiry and manual restriction context visible in the evidence panel', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(59),
        expires_at: '2026-10-20T00:00:00Z',
        manual_checkin_blocked: true,
        manual_checkin_reason: '重复签到节律',
      }],
    })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('[data-test="risk-details-59"]').trigger('click')

    const panel = wrapper.find('[data-testid="risk-detail-panel"]')
    expect(panel.text()).toContain('admin.registrationRisk.expires')
    expect(panel.text()).toContain('重复签到节律')
  })

  it('does not offer general risk unlock while manual check-in remains blocked', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(60),
        manual_checkin_blocked: true,
        manual_checkin_reason: '重复签到节律',
      }],
    })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-details-60"]').trigger('click')
    const panel = wrapper.find('[data-testid="risk-detail-panel"]')
    expect(panel.text()).toContain('admin.registrationRisk.manualCheckinBlocked')
    expect(panel.text()).toContain('重复签到节律')
    expect(panel.find('[data-test="risk-allow-detail-60"]').exists()).toBe(false)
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

    await wrapper.find('[data-test="risk-view-manual"]').trigger('click')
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

    await wrapper.find('[data-test="risk-details-53"]').trigger('click')
    await wrapper.find('[data-test="risk-lock-detail-53"]').trigger('click')
    expect(wrapper.text()).toContain('#53')
    expect(wrapper.text()).toContain('review@example.com')
    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.cancel')!.trigger('click')

    await wrapper.find('[data-test="risk-details-53"]').trigger('click')
    await wrapper.find('[data-test="risk-allow-detail-53"]').trigger('click')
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

    await wrapper.find('[data-test="risk-details-55"]').trigger('click')
    await wrapper.find('[data-test="risk-review-checkin-detail-55"]').trigger('click')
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
    expect(wrapper.findAll('[data-risk-row]')).toHaveLength(3)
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
    expect(wrapper.findAll('[data-risk-row]')).toHaveLength(1)
    await more().trigger('click')
    await flushPromises()
    expect(list).toHaveBeenNthCalledWith(3, 100, 1)
    expect(wrapper.findAll('[data-risk-row]')).toHaveLength(2)
    expect(wrapper.text()).not.toContain('List unavailable')
  })

  it('retries a failed appended page from its current offset', async () => {
    list.mockResolvedValueOnce({ items: [observation()], has_more: true })
      .mockRejectedValueOnce(new Error('List unavailable'))
      .mockResolvedValueOnce({ items: [observation(43)], has_more: false })
    const wrapper = mountView()
    const more = () => wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.loadMore')!
    await flushPromises()

    await more().trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="risk-retry"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-risk-row]')).toHaveLength(1)

    await wrapper.find('[data-test="risk-retry"]').trigger('click')
    await flushPromises()

    expect(list).toHaveBeenNthCalledWith(3, 100, 1)
    expect(wrapper.findAll('[data-risk-row]')).toHaveLength(2)
    expect(wrapper.text()).not.toContain('List unavailable')
  })

  it('shows the localized not-found message for a structured search 404', async () => {
    searchUser.mockRejectedValue({
      status: 404,
      error: 'user not found',
      message: 'Request failed with status code 404',
    })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-view-manual"]').trigger('click')
    await wrapper.find('input').setValue('missing@example.com')
    await wrapper.findAll('button').find(button => button.text().includes('admin.registrationRisk.searchUser'))!.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('admin.registrationRisk.userNotFound')
    expect(wrapper.text()).not.toContain('Request failed with status code 404')
  })

  it('requires a reason and keeps a failed lock open for retry', async () => {
    list.mockResolvedValueOnce({ items: [observation()] })
      .mockResolvedValueOnce({ items: [{ ...observation(), action: 'manual_lock' }] })
    lock.mockRejectedValueOnce(new Error('Audit unavailable')).mockResolvedValueOnce({})
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('[data-test="risk-details-44"]').trigger('click')
    await wrapper.find('[data-test="risk-lock-detail-44"]').trigger('click')
    const confirm = () => wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.confirm')!
    await confirm().trigger('click')
    expect(lock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('admin.registrationRisk.reasonRequired')
    await wrapper.find('#registration-risk-reason').setValue(' reviewed duplicate ')
    await confirm().trigger('click')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('Audit unavailable')
    expect(wrapper.find('textarea').exists()).toBe(true)
    expect(wrapper.find('[data-risk-row="44"]').text()).toContain('admin.registrationRisk.observe')
    await confirm().trigger('click')
    await flushPromises()
    expect(lock).toHaveBeenLastCalledWith(44, 'reviewed duplicate')
    expect(wrapper.find('#registration-risk-reason').exists()).toBe(false)
    expect(wrapper.find('[data-risk-row="44"]').text()).toContain('admin.registrationRisk.manualLock')
    expect(wrapper.find('[data-risk-row="44"]').findAll('button')).toHaveLength(2)
  })

  it('allows an observation directly without first locking the account', async () => {
    list.mockResolvedValueOnce({ items: [observation()] })
      .mockResolvedValueOnce({ items: [{ ...observation(), action: 'manual_unlock' }] })
    unlock.mockResolvedValue({})
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('[data-test="risk-details-44"]').trigger('click')
    await wrapper.find('[data-test="risk-allow-detail-44"]').trigger('click')
    await wrapper.find('#registration-risk-reason').setValue('verified legitimate customer')
    await wrapper.findAll('button').find(button => button.text() === 'admin.registrationRisk.confirm')!.trigger('click')
    await flushPromises()
    expect(unlock).toHaveBeenCalledWith(44, 'verified legitimate customer')
    expect(lock).not.toHaveBeenCalled()
    expect(wrapper.find('[data-risk-row="44"]').text()).toContain('admin.registrationRisk.manualUnlock')
  })

  it('keeps the queue compact and opens grouped evidence on demand', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(61),
        evidence: [{ signal: 'exact_fingerprint_repeat', detail: 'fingerprint_repeat' }],
      }],
    })
    const wrapper = mountView()
    await flushPromises()

    const row = wrapper.find('[data-risk-row="61"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('l***@example.com')
    expect(row.text()).not.toContain('admin.registrationRisk.evidenceDetails.fingerprint_repeat')

    await wrapper.find('[data-test="risk-details-61"]').trigger('click')

    expect(wrapper.text()).toContain('admin.registrationRisk.evidenceDetails.fingerprint_repeat')
    expect(wrapper.text()).toContain('admin.registrationRisk.associationNotice')
  })

  it('separates account check-in lookup from the risk review queue', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('#manual-risk-user').exists()).toBe(false)
    await wrapper.find('[data-test="risk-view-manual"]').trigger('click')
    expect(wrapper.find('#manual-risk-user').exists()).toBe(true)
    expect(wrapper.text()).toContain('admin.registrationRisk.manualCheckinScope')
  })

  it('returns to the page top when switching between review views', async () => {
    const scrollTo = vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    Object.defineProperty(window, 'scrollY', { configurable: true, value: 100 })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-view-manual"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-test="risk-view-queue"]').trigger('click')
    await flushPromises()
    await new Promise(resolve => setTimeout(resolve, 120))

    expect(scrollTo).toHaveBeenCalledWith(0, 0)
    expect(scrollTo.mock.calls.length).toBeGreaterThanOrEqual(2)
    scrollTo.mockRestore()
    Object.defineProperty(window, 'scrollY', { configurable: true, value: 0 })
  })

  it('shows account evidence before confirming a risk lock', async () => {
    list.mockResolvedValue({
      items: [{
        ...observation(62),
        evidence: [{ signal: 'exact_fingerprint_repeat', detail: 'fingerprint_repeat' }],
      }],
    })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-details-62"]').trigger('click')
    await wrapper.find('[data-test="risk-lock-detail-62"]').trigger('click')

    expect(wrapper.text()).toContain('admin.registrationRisk.evidenceDetails.fingerprint_repeat')
    expect(wrapper.text()).toContain('admin.registrationRisk.lockHint')
  })
})
