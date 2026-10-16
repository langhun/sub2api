import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  apiClient: { get, post },
}))

import {
  listRegistrationRisk,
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
