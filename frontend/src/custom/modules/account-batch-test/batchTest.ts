import { adminAPI } from '@/api/admin'
import { ADMIN_UI_REQUEST_HEADER } from '@/api/adminUIRequest'
import { buildApiUrl } from '@/api/client'
import type { ClaudeModel } from '@/types'

export type AccountTestTarget = { id: number; name: string; platform?: string }
export type AccountTestFilters = NonNullable<Parameters<typeof adminAPI.accounts.list>[2]>
export type AccountTestErrorCode = '401' | '429' | 'other'
export type AccountTestFailureReason = 'incompleteStream' | 'missingBody' | 'requestFailed' | 'sessionExpired' | 'timedOut'
export type AccountTestResult =
  | { status: 'success'; model: string; message: string }
  | { status: 'failed'; code: AccountTestErrorCode; message?: string; reason?: AccountTestFailureReason }

export const DEFAULT_CONCURRENCY = 3
export const MAX_CONCURRENCY = 10
const MODEL_LOOKUP_CONCURRENCY = 3
const MAX_SSE_LINE_LENGTH = 64 * 1024
const MAX_SSE_RESPONSE_BYTES = 2 * 1024 * 1024

export async function runWithConcurrency<T>(
  items: readonly T[],
  limit: number,
  signal: AbortSignal,
  work: (item: T) => Promise<boolean | void>
): Promise<void> {
  let next = 0
  let stopDispatch = false
  const workerCount = Math.min(items.length, Math.max(1, Math.trunc(limit)))
  await Promise.all(Array.from({ length: workerCount }, async () => {
    while (!signal.aborted && !stopDispatch && next < items.length) {
      if (await work(items[next++]) === false) stopDispatch = true
    }
  }))
}

export async function loadSampleTargets(
  limit: number,
  filters: AccountTestFilters,
  signal: AbortSignal,
  fetchPage: (
    page: number, pageSize: number, filters: AccountTestFilters, options: { signal: AbortSignal }
  ) => Promise<{ items: AccountTestTarget[]; pages: number }> = adminAPI.accounts.list
): Promise<AccountTestTarget[]> {
  const targets = new Map<number, AccountTestTarget>()
  const pageSize = Math.min(limit, 100)
  const query = { ...filters, group: 'ungrouped', lite: '1', include_scheduler_score: '0' }
  for (let page = 1; !signal.aborted; page++) {
    const result = await fetchPage(page, pageSize, query, { signal })
    for (const { id, name, platform } of result.items) {
      if (!targets.has(id)) targets.set(id, { id, name, platform })
      if (targets.size >= limit) break
    }
    if (targets.size >= limit || page >= result.pages || result.items.length === 0) break
  }
  return Array.from(targets.values())
}

export async function loadCommonModels(targets: readonly AccountTestTarget[], signal: AbortSignal): Promise<ClaudeModel[]> {
  const [first, ...remaining] = targets
  if (!first || signal.aborted) return []
  const firstModels = await adminAPI.accounts.getAvailableModels(first.id, { signal })
  const common = new Map(firstModels.filter(model => model.id).map(model => [model.id, model]))
  if (common.size === 0 || signal.aborted) return []

  let lookupFailed = false
  await runWithConcurrency(remaining, MODEL_LOOKUP_CONCURRENCY, signal, async (target) => {
    try {
      const models = await adminAPI.accounts.getAvailableModels(target.id, { signal })
      if (common.size === 0 || signal.aborted) return false
      const ids = new Set(models.map(model => model.id))
      for (const id of common.keys()) if (!ids.has(id)) common.delete(id)
      return common.size > 0
    } catch {
      lookupFailed = true
      return false
    }
  })
  if (signal.aborted || common.size === 0) return []
  if (lookupFailed) throw new Error('Could not load account models')
  return Array.from(common.values())
}

function classifyFailure(value: string): AccountTestErrorCode {
  if (/\b401\b|unauthorized/i.test(value)) return '401'
  if (/\b429\b|rate[\s_-]*limit/i.test(value)) return '429'
  return 'other'
}

export async function readAccountTest(id: number, modelId: string, signal: AbortSignal): Promise<AccountTestResult> {
  const response = await fetch(buildApiUrl(`/admin/accounts/${id}/test`), {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${localStorage.getItem('auth_token')}`,
      'Content-Type': 'application/json',
      [ADMIN_UI_REQUEST_HEADER]: '1'
    },
    body: JSON.stringify({ model_id: modelId }),
    signal
  })
  if (!response.ok) {
    if (response.status === 401) return { status: 'failed', code: 'other', reason: 'sessionExpired' }
    return { status: 'failed', code: 'other', message: `HTTP ${response.status}` }
  }
  if (!response.body) return { status: 'failed', code: 'other', reason: 'missingBody' }

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  let model = modelId
  let preview = ''
  let terminal: AccountTestResult | undefined
  let receivedBytes = 0
  let limitExceeded = false

  const readLine = (line: string) => {
    if (terminal || !line.startsWith('data:')) return
    let event: { type?: string; model?: string; text?: string; success?: boolean; error?: string; code?: string }
    try {
      event = JSON.parse(line.slice(5).trim())
    } catch {
      return
    }
    if (!event) return
    if (event.type === 'test_start' && event.model) model = event.model
    if (event.type === 'content' && event.text && preview.length < 200) {
      preview = (preview + event.text).replace(/\s+/g, ' ').slice(0, 200)
    }
    if (event.type === 'test_complete' && event.success === true) {
      terminal = { status: 'success', model, message: preview.trim() }
    } else if (event.type === 'error' || event.type === 'test_complete') {
      terminal = {
        status: 'failed',
        code: classifyFailure(`${event.code ?? ''} ${event.error ?? ''}`),
        message: event.error,
        reason: 'requestFailed'
      }
    }
  }

  try {
    // The handler may still recover the account state after sending test_complete.
    while (true) {
      const { done, value } = await reader.read()
      if (done) break
      receivedBytes += value.byteLength
      if (receivedBytes > MAX_SSE_RESPONSE_BYTES) {
        limitExceeded = true
        break
      }
      if (terminal) continue
      const chunk = decoder.decode(value, { stream: true })
      let start = 0
      while (!terminal && start < chunk.length) {
        const end = chunk.indexOf('\n', start)
        const boundary = end < 0 ? chunk.length : end
        if (buffer.length + boundary - start > MAX_SSE_LINE_LENGTH) {
          limitExceeded = true
          break
        }
        buffer += chunk.slice(start, boundary)
        if (end < 0) break
        readLine(buffer)
        buffer = ''
        start = end + 1
      }
      if (limitExceeded) break
    }
    if (!terminal && !limitExceeded) readLine(buffer + decoder.decode())
  } catch (error) {
    if (!terminal) throw error
  } finally {
    if (limitExceeded) void reader.cancel().catch(() => {})
    reader.releaseLock()
  }
  return terminal ?? { status: 'failed', code: 'other', reason: 'incompleteStream' }
}
