import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  apiClient: { get, post },
}))

import {
  applyRegistrationRiskGroupActions,
  inspectRegistrationRiskUser,
  listRegistrationRisk,
  listRegistrationRiskAudit,
  listRegistrationRiskGroups,
  lockRegistrationRisk,
  manualBlockCheckin,
  manualUnblockCheckin,
  searchRegistrationRiskUser,
  unlockRegistrationRisk,
} from '../admin-api'

describe('registration risk admin API', () => {
  beforeEach(() => {
    get.mockReset()
    post.mockReset()
  })

  it('loads the custom risk endpoint with its requested limit', async () => {
    get.mockResolvedValue({ data: { items: [] } })

    await expect(listRegistrationRisk(250)).resolves.toEqual({ items: [] })
    expect(get).toHaveBeenCalledWith('/custom/admin/registration-risk', { params: { limit: 250 } })
  })

  it('requests subsequent observation pages by offset', async () => {
    get.mockResolvedValue({ data: { items: [], has_more: false } })

    await expect(listRegistrationRisk(100, 100)).resolves.toEqual({ items: [], has_more: false })
    expect(get).toHaveBeenCalledWith('/custom/admin/registration-risk', { params: { limit: 100, offset: 100 } })
  })

  it('passes server-side group filters and pagination parameters', async () => {
    get.mockResolvedValue({ data: { groups: [], has_more: false, partial: false, snapshot_at: '' } })

    await listRegistrationRiskGroups({
      limit: 25,
      offset: 25,
      search: 'alice@example.com',
      category: 'exact',
      group_type: 'cluster',
      pending_only: true,
    })

    expect(get).toHaveBeenCalledWith('/custom/admin/registration-risk/groups', {
      params: {
        limit: 25,
        offset: 25,
        search: 'alice@example.com',
        category: 'exact',
        group_type: 'cluster',
        pending_only: true,
      },
    })
  })

  it('supports inspecting an account, listing audit logs, and submitting full lifecycle group actions', async () => {
    get.mockResolvedValueOnce({ data: { item: { user_id: 88 }, audit: [] } })
      .mockResolvedValueOnce({ data: { user_id: 88, items: [] } })
    post.mockResolvedValueOnce({ data: { group_id: 'g1', results: [{ user_id: 88, ok: true }] } })

    await inspectRegistrationRiskUser('alice@example.com')
    await listRegistrationRiskAudit(88, 20)
    await applyRegistrationRiskGroupActions({
      group_id: 'g1',
      user_ids: [88],
      actions: ['unlock', 'checkin_unblock'],
      reason: 'verified user',
      request_id: 'req-1',
    })

    expect(get).toHaveBeenNthCalledWith(1, '/custom/admin/registration-risk/inspect', { params: { query: 'alice@example.com' } })
    expect(get).toHaveBeenNthCalledWith(2, '/custom/admin/registration-risk/88/audit', { params: { limit: 20 } })
    expect(post).toHaveBeenCalledWith('/custom/admin/registration-risk/groups/actions', {
      group_id: 'g1',
      user_ids: [88],
      actions: ['unlock', 'checkin_unblock'],
      reason: 'verified user',
      request_id: 'req-1',
    })
  })

  it('submits a required review reason for both override actions', async () => {
    post.mockResolvedValue({ data: { user_id: 603, action: 'manual_unlock' } })

    await unlockRegistrationRisk(603, '已完成充值并人工复核')
    await lockRegistrationRisk(603, '重复注册特征复核')

    expect(post).toHaveBeenNthCalledWith(1, '/custom/admin/registration-risk/603/unlock', { reason: '已完成充值并人工复核' })
    expect(post).toHaveBeenNthCalledWith(2, '/custom/admin/registration-risk/603/lock', { reason: '重复注册特征复核' })
  })

  it('searches by a supplied email or user ID and submits the independent check-in restriction', async () => {
    get.mockResolvedValue({ data: { user_id: 603, email: 'user@example.com', manual_checkin_blocked: false, manual_checkin_reason: '' } })
    post.mockResolvedValue({ data: { user_id: 603, manual_checkin_blocked: true } })

    await searchRegistrationRiskUser('user@example.com')
    await manualBlockCheckin(603, '人工复核羊毛账号')
    await manualUnblockCheckin(603, '复核完成')

    expect(get).toHaveBeenCalledWith('/custom/admin/registration-risk/search', { params: { query: 'user@example.com' } })
    expect(post).toHaveBeenNthCalledWith(1, '/custom/admin/registration-risk/manual-checkin-block', { user_id: 603, reason: '人工复核羊毛账号' })
    expect(post).toHaveBeenNthCalledWith(2, '/custom/admin/registration-risk/603/manual-checkin-unblock', { reason: '复核完成' })
  })
})
