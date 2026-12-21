import { adminAPI } from '@/api/admin'
import { ADMIN_UI_REQUEST_HEADER } from '@/api/adminUIRequest'
import { buildApiUrl } from '@/api/client'

export type AccountTestTarget = { id: number; name: string; platform?: string }
export type AccountTestFilters = NonNullable<Parameters<typeof adminAPI.accounts.list>[2]>
export type AccountTestScope = 'page' | 'selected' | 'sample'
export const accountTestErrorCodes = [
  'invalidAccount', 'quotaExhausted', 'rateLimited', 'permissionDenied', 'accountMissing', 'noModels',
  'noTestModel', 'modelUnavailable', 'modelLookupFailed', 'configuration', 'timedOut', 'network',
  'upstream', 'invalidRequest', 'incompleteStream', 'serviceError', 'sessionExpired', 'other'
] as const
export type AccountTestErrorCode = typeof accountTestErrorCodes[number]
type AccountTestFailure = {
  status: 'failed'
  code: AccountTestErrorCode
  model?: string
  message?: string
  phase: 'models' | 'test'
}
export type AccountTestResult =
  | { status: 'success'; model: string }
  | AccountTestFailure

const CONCURRENCY = 6
const MODEL_TIMEOUT = 15_000
const TEST_TIMEOUT = 60_000
const MAX_SSE_LINE_LENGTH = 64 * 1024
const MAX_SSE_RESPONSE_BYTES = 2 * 1024 * 1024
const knownCodes: ReadonlySet<string> = new Set(accountTestErrorCodes)
const nonTextModel = /(?:^|\/)(?:gpt-image-|grok-imagine|grok-video|dall-e|whisper)|embedding|-tts|-realtime|^gemini-.*-image/i
const preferredModels: Record<string, readonly string[]> = {
  openai: ['gpt-5.4-mini', 'gpt-5.4', 'gpt-5.6-sol'],
  anthropic: ['claude-sonnet-4-6'],
  gemini: ['gemini-3.5-flash', 'gemini-2.5-flash'],
  antigravity: ['claude-sonnet-4-6', 'gemini-3.5-flash', 'gemini-2.5-flash'],
  grok: ['grok-4-1-fast-non-reasoning']
}

export async function runWithConcurrency<T>(
  items: readonly T[],
  limit: number,
  signal: AbortSignal,
  work: (item: T) => Promise<void>
): Promise<void> {
  let next = 0
  const workerCount = Math.min(items.length, Math.max(1, Math.trunc(limit)))
  await Promise.all(Array.from({ length: workerCount }, async () => {
    while (!signal.aborted && next < items.length) {
      await work(items[next++])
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

function isAccountTestErrorCode(value: unknown): value is AccountTestErrorCode {
  return typeof value === 'string' && knownCodes.has(value)
}

function failed(code: AccountTestErrorCode, phase: AccountTestFailure['phase'], model?: string, message?: string): AccountTestFailure {
  return { status: 'failed', code, phase, model, message }
}

async function accountTestRequest<T>(
  signal: AbortSignal,
  phase: AccountTestFailure['phase'],
  perform: (signal: AbortSignal) => Promise<T>,
  model?: string
): Promise<T | AccountTestFailure> {
  if (signal.aborted) return failed('other', phase, model)
  const request = new AbortController()
  const cancel = () => request.abort()
  signal.addEventListener('abort', cancel, { once: true })
  const timeout = setTimeout(cancel, phase === 'models' ? MODEL_TIMEOUT : TEST_TIMEOUT)

  try {
    return await perform(request.signal)
  } catch (error) {
    if (request.signal.aborted) return failed('timedOut', phase, model)
    if (phase === 'test') return failed('network', phase, model)
    const failure = error as { status?: number; reason?: string; message?: string } | undefined
    if (failure?.status === 401) return failed('sessionExpired', phase)
    if (isAccountTestErrorCode(failure?.reason)) return failed(failure.reason, phase, undefined, failure.message)
    return failed('modelLookupFailed', phase, undefined, failure?.status ? `HTTP ${failure.status}` : undefined)
  } finally {
    clearTimeout(timeout)
    signal.removeEventListener('abort', cancel)
  }
}

export function loadBatchTestModel(target: AccountTestTarget, signal: AbortSignal): Promise<string | AccountTestFailure> {
  return accountTestRequest(signal, 'models', async lookupSignal => {
    const catalog = await adminAPI.accounts.getBatchTestModels(target.id, lookupSignal)
    lookupSignal.throwIfAborted()
    if (!Array.isArray(catalog?.models)) return failed('modelLookupFailed', 'models')
    const ids = catalog.models.map(entry => entry.id.trim()).filter(Boolean)
    if (ids.length === 0) return failed('noModels', 'models')

    const excluded = new Set(catalog.excluded_model_ids)
    const usable = ids.filter(id => !excluded.has(id) && !id.includes('*') && !nonTextModel.test(id))
    const model = preferredModels[target.platform ?? '']?.find(id => usable.includes(id)) ?? usable.sort()[0]
    return model ?? failed('noTestModel', 'models')
  })
}

export async function runBatchTests(targets: readonly AccountTestTarget[], signal: AbortSignal, progress: {
  reading: (id: number) => void
  modelReady: (id: number, model: string) => void
  testing: (id: number, model: string) => void
  finished: (target: AccountTestTarget, result: AccountTestResult) => void
}): Promise<void> {
  const ready: { target: AccountTestTarget; model: string }[] = []
  const activeTests = new Set<Promise<void>>()
  let nextTest = 0

  // Read catalogs independently so slow probes don't delay model discovery for the rest of the batch.
  function dispatchTests() {
    while (!signal.aborted && activeTests.size < CONCURRENCY && nextTest < ready.length) {
      const { target, model } = ready[nextTest++]
      progress.testing(target.id, model)
      const probe = accountTestRequest(signal, 'test', requestSignal => readAccountTest(target.id, model, requestSignal), model)
        .then(result => {
          if (!signal.aborted) progress.finished(target, result)
        })
        .finally(() => {
          activeTests.delete(probe)
          dispatchTests()
        })
      activeTests.add(probe)
    }
  }

  await runWithConcurrency(targets, CONCURRENCY, signal, async target => {
    progress.reading(target.id)
    const model = await loadBatchTestModel(target, signal)
    if (signal.aborted) return
    if (typeof model !== 'string') {
      progress.finished(target, model)
      return
    }
    progress.modelReady(target.id, model)
    ready.push({ target, model })
    dispatchTests()
  })
  while (activeTests.size) await Promise.all(activeTests)
}

export async function readAccountTest(id: number, modelId: string, signal: AbortSignal): Promise<AccountTestResult> {
  const response = await fetch(buildApiUrl(`/admin/accounts/${id}/test`), {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${localStorage.getItem('auth_token')}`,
      'Content-Type': 'application/json',
      [ADMIN_UI_REQUEST_HEADER]: '1'
    },
    body: JSON.stringify({ model_id: modelId, batch: true }),
    signal
  })
  if (!response.ok) {
    if (response.status === 401) return failed('sessionExpired', 'test', modelId)
    return failed('serviceError', 'test', modelId, `HTTP ${response.status}`)
  }
  if (!response.body) return failed('incompleteStream', 'test', modelId)

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  let model = modelId
  let terminal: AccountTestResult | undefined
  let receivedBytes = 0
  let limitExceeded = false

  const readLine = (line: string) => {
    if (terminal || !line.startsWith('data:')) return
    let event: { type?: string; model?: string; success?: boolean; error?: string; code?: string }
    try {
      event = JSON.parse(line.slice(5).trim())
    } catch {
      return
    }
    if (!event) return
    if (event.type === 'test_start' && event.model) model = event.model
    if (event.type === 'test_complete' && event.success === true) {
      terminal = { status: 'success', model }
    } else if (event.type === 'error' || event.type === 'test_complete') {
      // Batch events carry classified, redacted detail. Older or malformed events may carry raw errors.
      terminal = isAccountTestErrorCode(event.code)
        ? failed(event.code, 'test', model, event.error)
        : failed('other', 'test', model)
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
  return terminal ?? failed('incompleteStream', 'test', model)
}
