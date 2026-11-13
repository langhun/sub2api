import { apiClient } from '@/api/client'

export type RegistrationRiskAction = 'none' | 'observe' | 'medium' | 'high' | 'manual_lock' | 'manual_unlock'

export interface RegistrationRiskEvidence {
  signal: string
  detail: string
}

export interface RegistrationRiskRelatedAccount {
  user_id: number
  email: string
  signal_types?: string[]
}

export interface RegistrationRiskCheckinCorrelation {
  user_id: number
  email: string
  relation: string
  shared_days: number
  latest_shared_at: string | null
}

export interface RegistrationRiskEventCounts {
  fingerprint_repeats: number
  cluster_registrations: number
  checkin_pair_days: number
}

export interface RegistrationRiskItem {
  user_id: number
  email: string
  score: number
  action: RegistrationRiskAction | string
  signals: string[]
  /** Added by the risk API; optional for compatibility with older responses. */
  evidence?: RegistrationRiskEvidence[]
  profile_present?: boolean
  event_only?: boolean
  event_sources?: string[]
  event_counts?: RegistrationRiskEventCounts
  last_event_at?: string | null
  related_accounts?: RegistrationRiskRelatedAccount[]
  checkin_correlations?: RegistrationRiskCheckinCorrelation[]
  expires_at: string | null
  payment_unlocked: boolean
  manual_checkin_blocked?: boolean
  manual_checkin_reason?: string
}

export interface RegistrationRiskUser {
  user_id: number
  email: string
  manual_checkin_blocked: boolean
  manual_checkin_reason: string
}

export interface RegistrationRiskCheckinResponse {
  user_id: number
  manual_checkin_blocked: boolean
}

export interface RegistrationRiskListResponse {
  items: RegistrationRiskItem[]
  has_more?: boolean
}

export interface RegistrationRiskGroupEvidence {
  source_user_id: number
  target_user_id: number
  type: string
  category: 'exact' | 'corroborated' | 'association' | 'temporal'
  observed_at?: string
  shared_days?: number
  observation: string
  caveat: string
}

export interface RegistrationRiskGroup {
  group_id: string
  members: RegistrationRiskItem[]
  evidence: RegistrationRiskGroupEvidence[]
  member_count: number
  partial: boolean
  strongest_category: string
  latest_evidence_at?: string | null
}

export interface RegistrationRiskGroupPage {
  groups: RegistrationRiskGroup[]
  has_more: boolean
  partial: boolean
  snapshot_at: string
}

export interface RegistrationRiskGroupActionRequest {
  group_id: string
  user_ids: number[]
  actions: ('lock' | 'checkin_block')[]
  reason: string
  request_id: string
}

export interface RegistrationRiskGroupActionResponse {
  group_id: string
  idempotent?: boolean
  results: { user_id: number; ok: boolean; error?: string }[]
}

export interface RegistrationRiskOverrideResponse {
  user_id: number
  action: RegistrationRiskAction | string
}

export async function listRegistrationRisk(limit = 100, offset = 0): Promise<RegistrationRiskListResponse> {
  const { data } = await apiClient.get<RegistrationRiskListResponse>('/custom/admin/registration-risk', {
    params: { limit, ...(offset > 0 ? { offset } : {}) },
  })
  return data
}

export async function listRegistrationRiskGroups(limit = 25, offset = 0): Promise<RegistrationRiskGroupPage> {
  const { data } = await apiClient.get<RegistrationRiskGroupPage>('/custom/admin/registration-risk/groups', {
    params: { limit, ...(offset > 0 ? { offset } : {}) },
  })
  return data
}

export async function applyRegistrationRiskGroupActions(
  request: RegistrationRiskGroupActionRequest,
): Promise<RegistrationRiskGroupActionResponse> {
  const { data } = await apiClient.post<RegistrationRiskGroupActionResponse>(
    '/custom/admin/registration-risk/groups/actions',
    request,
  )
  return data
}

export async function unlockRegistrationRisk(userID: number, reason: string): Promise<RegistrationRiskOverrideResponse> {
  const { data } = await apiClient.post<RegistrationRiskOverrideResponse>(
    `/custom/admin/registration-risk/${userID}/unlock`,
    { reason },
  )
  return data
}

export async function lockRegistrationRisk(userID: number, reason: string): Promise<RegistrationRiskOverrideResponse> {
  const { data } = await apiClient.post<RegistrationRiskOverrideResponse>(
    `/custom/admin/registration-risk/${userID}/lock`,
    { reason },
  )
  return data
}

export async function searchRegistrationRiskUser(query: string): Promise<RegistrationRiskUser> {
  const { data } = await apiClient.get<RegistrationRiskUser>('/custom/admin/registration-risk/search', {
    params: { query },
  })
  return data
}

export async function manualBlockCheckin(userID: number, reason: string): Promise<RegistrationRiskCheckinResponse> {
  const { data } = await apiClient.post<RegistrationRiskCheckinResponse>(
    '/custom/admin/registration-risk/manual-checkin-block',
    { user_id: userID, reason },
  )
  return data
}

export async function manualUnblockCheckin(userID: number, reason: string): Promise<RegistrationRiskCheckinResponse> {
  const { data } = await apiClient.post<RegistrationRiskCheckinResponse>(
    `/custom/admin/registration-risk/${userID}/manual-checkin-unblock`,
    { reason },
  )
  return data
}

const registrationRiskAPI = {
  list: listRegistrationRisk,
  listGroups: listRegistrationRiskGroups,
  groupActions: applyRegistrationRiskGroupActions,
  unlock: unlockRegistrationRisk,
  lock: lockRegistrationRisk,
  searchUser: searchRegistrationRiskUser,
  manualBlockCheckin,
  manualUnblockCheckin,
}

export default registrationRiskAPI
