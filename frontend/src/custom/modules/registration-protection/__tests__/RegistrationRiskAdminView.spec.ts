import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'

import RegistrationRiskView from '../RegistrationRiskAdminView.vue'

const {
  list,
  listGroups,
  groupActions,
  lock,
  unlock,
  searchUser,
  inspectUser,
  listAudit,
  manualBlock,
  manualUnblock,
  showError,
} = vi.hoisted(() => ({
  list: vi.fn(),
  listGroups: vi.fn(),
  groupActions: vi.fn(),
  lock: vi.fn(),
  unlock: vi.fn(),
  searchUser: vi.fn(),
  inspectUser: vi.fn(),
  listAudit: vi.fn(),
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
    inspectUser,
    listAudit,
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
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key,
      te: (key: string) => !key.endsWith('.future_signal'),
    }),
  }
})

function observation(userID = 44, overrides: Record<string, unknown> = {}) {
  return {
    user_id: userID,
    email: `user${userID}@example.com`,
    score: 2,
    action: 'observe',
    signals: ['exact_fingerprint_repeat'],
    evidence: [{ signal: 'exact_fingerprint_repeat', detail: 'fingerprint_repeat' }],
    related_accounts: [{ user_id: 43, email: 'duplicate@example.com' }],
    expires_at: '2026-09-24T00:00:00Z',
    payment_unlocked: false,
    ...overrides,
  }
}

function mountView(attachTo?: Element) {
  return mount(RegistrationRiskView, {
    attachTo,
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' },
        RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
        Icon: true,
      },
    },
  })
}

describe('admin RegistrationRiskView', () => {
  enableAutoUnmount(afterEach)

  beforeEach(() => {
    list.mockReset().mockResolvedValue({ items: [] })
    listGroups.mockReset()
    listGroups.mockImplementation(async (queryOrLimit: any = 25, offsetArg = 0) => {
      const offset = typeof queryOrLimit === 'object' ? (queryOrLimit.offset ?? 0) : offsetArg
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
      return {
        groups,
        has_more: Boolean(response.has_more),
        partial: false,
        snapshot_at: '2026-12-07T10:00:00Z',
        summary: {
          total_groups: groups.length,
          cluster_groups: groups.filter((g: any) => g.member_count > 1).length,
          singleton_groups: groups.filter((g: any) => g.member_count <= 1).length,
          exact_groups: groups.filter((g: any) => g.strongest_category === 'exact').length,
          pending_accounts: items.filter((i: any) => i.event_only || i.manual_checkin_blocked || ['medium', 'high', 'manual_lock'].includes(i.action)).length,
        },
      }
    })
    groupActions.mockReset().mockResolvedValue({ results: [] })
    lock.mockReset().mockResolvedValue({})
    unlock.mockReset().mockResolvedValue({})
    searchUser.mockReset()
    inspectUser.mockReset()
    listAudit.mockReset().mockResolvedValue({ user_id: 0, items: [] })
    manualBlock.mockReset().mockResolvedValue({ user_id: 0, manual_checkin_blocked: true })
    manualUnblock.mockReset().mockResolvedValue({ user_id: 0, manual_checkin_blocked: false })
    showError.mockReset()
  })

  it('renders layered cluster and singleton sections without legacy dead code or duplicate filters', async () => {
    listGroups.mockResolvedValueOnce({
      groups: [
        {
          group_id: 'cluster-1',
          member_count: 2,
          partial: false,
          strongest_category: 'exact',
          members: [observation(201), observation(202, { action: 'high', score: 5 })],
          evidence: [{
            source_user_id: 201,
            target_user_id: 202,
            type: 'exact_fingerprint',
            category: 'exact',
            observation: 'same fingerprint',
            caveat: 'association only',
          }],
        },
        {
          group_id: 'solo-1',
          member_count: 1,
          partial: false,
          strongest_category: 'none',
          members: [observation(301, { event_only: true, signals: [], event_sources: ['network_ua_cluster'] })],
          evidence: [],
        },
      ],
      has_more: false,
      partial: false,
      snapshot_at: '2026-12-07T10:00:00Z',
      summary: { total_groups: 2, cluster_groups: 1, singleton_groups: 1, exact_groups: 1, pending_accounts: 2 },
    })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="legacy-risk-queue"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-test="risk-filter-pending"]')).toHaveLength(1)
    expect(wrapper.find('[data-test="risk-settings-link"]').attributes('href')).toBe('/admin/settings')
    expect(wrapper.find('[data-testid="risk-cluster-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="risk-singleton-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-risk-group="solo-1"]').text()).not.toContain('admin.registrationRisk.singletonGroup')
    expect(wrapper.find('[data-testid="risk-bulk-toolbar"]').exists()).toBe(false)
  })

  it('shows the bulk toolbar on demand and submits full lifecycle group actions via confirmation modal', async () => {
    listGroups.mockResolvedValue({
      groups: [{
        group_id: 'cluster-actions',
        member_count: 2,
        partial: false,
        strongest_category: 'exact',
        members: [
          observation(201, { event_only: true, signals: [], event_sources: ['fingerprint_repeat'] }),
          observation(202, { action: 'manual_lock', manual_checkin_blocked: true }),
        ],
        evidence: [{
          source_user_id: 201,
          target_user_id: 202,
          type: 'exact_fingerprint',
          category: 'exact',
          observation: 'same fingerprint',
          caveat: 'association only',
        }],
      }],
      has_more: false,
      partial: false,
      snapshot_at: '2026-12-07T10:00:00Z',
    })
    groupActions.mockResolvedValueOnce({
      group_id: 'cluster-actions',
      results: [{ user_id: 201, ok: true }, { user_id: 202, ok: true }],
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-select-group-cluster-actions"]').trigger('click')
    const toolbar = wrapper.find('[data-testid="risk-bulk-toolbar"]')
    expect(toolbar.exists()).toBe(true)

    // Conflicting actions disable each other
    await toolbar.find('input[value="unlock"]').setValue(true)
    expect((toolbar.find('input[value="lock"]').element as HTMLInputElement).disabled).toBe(true)
    await toolbar.find('input[value="checkin_unblock"]').setValue(true)
    expect((toolbar.find('input[value="checkin_block"]').element as HTMLInputElement).disabled).toBe(true)

    await toolbar.find('[data-test="risk-bulk-review"]').trigger('click')
    await wrapper.find('#registration-risk-reason').setValue('verified group release')
    await wrapper.find('[data-test="risk-action-confirm"]').trigger('click')
    await flushPromises()

    expect(groupActions).toHaveBeenCalledWith(expect.objectContaining({
      group_id: 'cluster-actions',
      user_ids: [201, 202],
      actions: ['unlock', 'checkin_unblock'],
      reason: 'verified group release',
    }))
  })

  it('passes server-side filter parameters when toggling group type, category, and pending filter', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-type-cluster"]').trigger('click')
    await wrapper.find('[data-test="risk-category-filter"]').setValue('exact')
    await wrapper.find('[data-test="risk-filter-pending"]').setValue(true)
    await flushPromises()

    expect(listGroups).toHaveBeenLastCalledWith(expect.objectContaining({
      limit: 25,
      offset: 0,
      group_type: 'cluster',
      category: 'exact',
      pending_only: true,
    }))
  })

  it('ignores a slow response from an earlier filter', async () => {
    const page = { groups: [], has_more: false, partial: false, snapshot_at: '' }
    let finishEarlier!: (response: typeof page) => void
    const wrapper = mountView()
    await flushPromises()
    listGroups.mockImplementationOnce(() => new Promise(resolve => { finishEarlier = resolve }))
    listGroups.mockResolvedValueOnce(page)

    await wrapper.find('[data-test="risk-type-cluster"]').trigger('click')
    await wrapper.find('[data-test="risk-type-singleton"]').trigger('click')
    await flushPromises()
    finishEarlier({ ...page, partial: true })
    await flushPromises()

    expect(listGroups).toHaveBeenLastCalledWith(expect.objectContaining({ group_type: 'singleton' }))
    expect(wrapper.text()).not.toContain('admin.registrationRisk.partialSnapshot')
  })

  it('loads audit timeline inside the detail modal and allows direct lifecycle actions even on event-only accounts', async () => {
    list.mockResolvedValue({
      items: [observation(51, {
        email: 'event@example.com',
        profile_present: false,
        event_only: true,
        signals: [],
        evidence: [],
        event_sources: ['fingerprint_repeat', 'network_ua_cluster'],
        event_counts: { fingerprint_repeats: 2, cluster_registrations: 1, checkin_pair_days: 0 },
        last_event_at: '2026-10-16T10:00:00Z',
      })],
    })
    listAudit.mockResolvedValueOnce({
      user_id: 51,
      items: [{
        id: 9,
        user_id: 51,
        action: 'manual_checkin_block',
        reason: 'suspicious check-in burst',
        risk_score: 0,
        signals: ['fast_checkin'],
        group_id: 'g-12345678',
        request_id: 'req-9',
        created_at: '2026-12-07T09:00:00Z',
      }],
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-details-51"]').trigger('click')
    await flushPromises()

    expect(listAudit).toHaveBeenCalledWith(51, 50)
    const panel = wrapper.find('[data-testid="risk-detail-panel"]')
    expect(panel.text()).toContain('suspicious check-in burst')
    expect(panel.text()).toContain('admin.registrationRisk.auditActions.manual_checkin_block')
    expect(panel.find('[data-test="risk-lock-detail-51"]').exists()).toBe(true)
    expect(panel.find('[data-test="risk-allow-detail-51"]').exists()).toBe(true)
    expect(panel.find('[data-test="risk-checkin-block-detail-51"]').exists()).toBe(true)

    await panel.find('[data-test="risk-lock-detail-51"]').trigger('click')
    await wrapper.find('#registration-risk-reason').setValue('confirmed event-only lock')
    await wrapper.find('[data-test="risk-action-confirm"]').trigger('click')
    await flushPromises()

    expect(lock).toHaveBeenCalledWith(51, 'confirmed event-only lock')
  })

  it('supports the full account inspector view and handles 404 errors cleanly', async () => {
    inspectUser.mockResolvedValueOnce({
      item: observation(88, {
        email: 'alice@example.com',
        score: 5,
        action: 'high',
        manual_checkin_blocked: true,
        manual_checkin_reason: 'bot cadence',
      }),
      audit: [{
        id: 1,
        user_id: 88,
        action: 'manual_checkin_block',
        reason: 'bot cadence',
        risk_score: 5,
        signals: ['cluster_6h'],
        group_id: '',
        request_id: '',
        created_at: '2026-12-07T08:00:00Z',
      }],
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-view-inspector"]').trigger('click')
    await wrapper.find('#risk-inspector-query').setValue('alice@example.com')
    await wrapper.find('[data-test="risk-inspector-search"]').trigger('click')
    await flushPromises()

    expect(inspectUser).toHaveBeenCalledWith('alice@example.com')
    expect(wrapper.find('[data-testid="risk-inspector-view"]').text()).toContain('alice@example.com')
    expect(wrapper.find('[data-testid="risk-inspector-view"]').text()).toContain('bot cadence')

    // Unblock check-in directly from inspector
    await wrapper.find('[data-test="risk-checkin-unblock-detail-88"]').trigger('click')
    await wrapper.find('#registration-risk-reason').setValue('verified legitimate user')
    inspectUser.mockResolvedValueOnce({
      item: observation(88, { email: 'alice@example.com', manual_checkin_blocked: false }),
      audit: [],
    })
    await wrapper.find('[data-test="risk-action-confirm"]').trigger('click')
    await flushPromises()
    expect(manualUnblock).toHaveBeenCalledWith(88, 'verified legitimate user')
    expect(inspectUser).toHaveBeenLastCalledWith('88')

    inspectUser.mockRejectedValueOnce({ status: 404, error: 'user not found', message: '404' })
    await wrapper.find('#risk-inspector-query').setValue('missing@example.com')
    await wrapper.find('[data-test="risk-inspector-search"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="risk-inspector-view"]').text()).toContain('admin.registrationRisk.userNotFound')
    expect(wrapper.find('[data-testid="risk-audit-timeline"]').exists()).toBe(false)
  })

  it('jumps from detail modal to inspector with the selected user loaded', async () => {
    list.mockResolvedValue({ items: [observation(66, { email: 'jump@example.com' })] })
    inspectUser.mockResolvedValueOnce({ item: observation(66, { email: 'jump@example.com' }), audit: [] })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-details-66"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-test="risk-open-inspector-66"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="risk-inspector-view"]').exists()).toBe(true)
    expect(inspectUser).toHaveBeenCalledWith('66')
  })

  it('requires a review reason and keeps failed actions open for retry', async () => {
    list.mockResolvedValue({ items: [observation(44)] })
    lock.mockRejectedValueOnce(new Error('Audit unavailable')).mockResolvedValueOnce({})

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-lock-44"]').trigger('click')
    await wrapper.find('[data-test="risk-action-confirm"]').trigger('click')
    expect(lock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('admin.registrationRisk.reasonRequired')

    await wrapper.find('#registration-risk-reason').setValue(' reviewed duplicate ')
    await wrapper.find('[data-test="risk-action-confirm"]').trigger('click')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('Audit unavailable')
    expect(wrapper.find('#registration-risk-reason').exists()).toBe(true)

    await wrapper.find('[data-test="risk-action-confirm"]').trigger('click')
    await flushPromises()
    expect(lock).toHaveBeenLastCalledWith(44, 'reviewed duplicate')
    expect(wrapper.find('#registration-risk-reason').exists()).toBe(false)
  })

  it('opens snapshot caveat tooltip via keyboard focus and handles initial load failure', async () => {
    listGroups.mockRejectedValueOnce(new Error('List unavailable'))
    const wrapper = mountView(document.body)
    await flushPromises()

    expect(wrapper.text()).toContain('List unavailable')
    expect(wrapper.find('[data-test="risk-retry-empty"]').exists()).toBe(true)

    const trigger = wrapper.find('[data-test="risk-snapshot-help"]')
    await trigger.trigger('focus')
    await flushPromises()
    const tooltip = [...document.body.querySelectorAll<HTMLElement>('[role="tooltip"]')]
      .find((element) => element.style.display !== 'none')
    expect(tooltip?.textContent).toContain('admin.registrationRisk.snapshotCaveat')
    wrapper.unmount()
  })

  it('returns to page top when switching between queue and inspector views', async () => {
    const scrollTo = vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    Object.defineProperty(window, 'scrollY', { configurable: true, value: 120 })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="risk-view-inspector"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-test="risk-view-queue"]').trigger('click')
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 120))

    expect(scrollTo).toHaveBeenCalledWith(0, 0)
    scrollTo.mockRestore()
    Object.defineProperty(window, 'scrollY', { configurable: true, value: 0 })
  })
})
