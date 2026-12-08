import { afterEach, describe, expect, it, vi } from 'vitest'
import { adminAPI } from '@/api/admin'
import { loadCommonModels, loadSampleTargets, readAccountTest, runWithConcurrency } from '../batchTest'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('account batch test', () => {
  it('reads split SSE chunks and uses the same admin request contract as the single account test', async () => {
    const encode = new TextEncoder()
    const frames = encode.encode(
      'data: {"type":"test_start","model":"upstream-model"}\r\n\r\n' +
      'data: {"type":"content","text":"你好"}\r\n\r\n' +
      'data: {"type":"test_complete","success":true}'
    )
    const split = frames.indexOf(0xe4) + 1
    const fetchTest = vi.fn().mockResolvedValue({
      ok: true,
      body: new ReadableStream({
        start(controller) {
          controller.enqueue(frames.slice(0, split))
          controller.enqueue(frames.slice(split))
          controller.close()
        }
      })
    })
    vi.stubGlobal('fetch', fetchTest)
    const signal = new AbortController().signal

    await expect(readAccountTest(41, '', signal)).resolves.toMatchObject({
      status: 'success', model: 'upstream-model', message: '你好'
    })
    expect(fetchTest).toHaveBeenCalledWith(expect.stringMatching(/\/admin\/accounts\/41\/test$/), expect.objectContaining({
      method: 'POST',
      headers: expect.objectContaining({ 'X-Admin-UI-Request': '1' }),
      body: '{"model_id":""}',
      signal
    }))
  })

  it('reports upstream 401 and never treats a stream without a terminal event as success', async () => {
    const stream = (body: string) => ({
      ok: true,
      body: new ReadableStream({
        start(controller) {
          controller.enqueue(new TextEncoder().encode(body))
          controller.close()
        }
      })
    })
    vi.stubGlobal('fetch', vi.fn()
      .mockResolvedValueOnce(stream('data: {"type":"error","error":"upstream returned 401"}\n\n'))
      .mockResolvedValueOnce(stream('data: {"type":"content","text":"hi"}\n\n')))
    const signal = new AbortController().signal

    await expect(readAccountTest(1, 'model', signal)).resolves.toMatchObject({
      status: 'failed', code: '401', message: 'upstream returned 401'
    })
    await expect(readAccountTest(2, 'model', signal)).resolves.toMatchObject({
      status: 'failed', code: 'other', reason: 'incompleteStream'
    })
  })

  it('distinguishes an expired admin session from an upstream account failure', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 401 }))
    await expect(readAccountTest(22, '', new AbortController().signal)).resolves.toEqual({
      status: 'failed', code: 'other', reason: 'sessionExpired'
    })
  })

  it('keeps a confirmed result when the connection drops after the completion event', async () => {
    const body = new ReadableStream({
      start(controller) {
        controller.enqueue(new TextEncoder().encode('data: {"type":"test_complete","success":true}\n\n'))
      },
      pull(controller) {
        controller.error(new Error('connection dropped'))
      }
    })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, body }))

    await expect(readAccountTest(1, 'model', new AbortController().signal)).resolves.toMatchObject({
      status: 'success', model: 'model'
    })
  })

  it('cancels the response when consecutive chunks exceed the SSE line limit', async () => {
    const cancel = vi.fn()
    const chunk = new Uint8Array(48 * 1024).fill(0x61)
    let reads = 0
    const body = new ReadableStream({
      pull(controller) {
        if (reads++ === 3) controller.close()
        else controller.enqueue(chunk)
      },
      cancel
    })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, body }))

    await expect(readAccountTest(1, 'model', new AbortController().signal)).resolves.toMatchObject({
      status: 'failed', reason: 'incompleteStream'
    })
    expect(cancel).toHaveBeenCalledOnce()
    expect(body.locked).toBe(false)
  })

  it('stops launching queued requests after cancellation and bounds simultaneous requests', async () => {
    const controller = new AbortController()
    let release!: () => void
    const gate = new Promise<void>(resolve => { release = resolve })
    const workers = vi.fn(async () => { await gate })
    const run = runWithConcurrency([1, 2, 3, 4], 2, controller.signal, workers)

    expect(workers.mock.calls).toHaveLength(2)
    controller.abort()
    release()
    await run
    expect(workers.mock.calls).toHaveLength(2)
  })

  it('does not request more model lists when the first account has no models', async () => {
    const getModels = vi.spyOn(adminAPI.accounts, 'getAvailableModels').mockResolvedValue([])
    const targets = Array.from({ length: 100 }, (_, index) => ({ id: index + 1, name: `Account ${index + 1}` }))
    const signal = new AbortController().signal

    await expect(loadCommonModels(targets, signal)).resolves.toEqual([])
    expect(getModels).toHaveBeenCalledTimes(1)
    expect(getModels).toHaveBeenCalledWith(1, { signal })
  })

  it('stops dispatching queued model lookups once two lists have no models in common', async () => {
    const getModels = vi.spyOn(adminAPI.accounts, 'getAvailableModels').mockImplementation(async id => [
      { id: `model-${id}`, display_name: `Model ${id}`, type: 'model', created_at: '' }
    ])
    const targets = Array.from({ length: 100 }, (_, index) => ({ id: index + 1, name: `Account ${index + 1}` }))

    await expect(loadCommonModels(targets, new AbortController().signal)).resolves.toEqual([])
    expect(getModels.mock.calls.length).toBeGreaterThanOrEqual(2)
    expect(getModels.mock.calls.length).toBeLessThanOrEqual(4)
  })

  it('samples only ungrouped accounts matching the active filters across pages', async () => {
    const fetchPage = vi.fn()
      .mockResolvedValueOnce({
        items: Array.from({ length: 100 }, (_, id) => ({ id: id + 1, name: `Account ${id + 1}` })),
        pages: 3
      })
      .mockResolvedValueOnce({ items: [{ id: 101, name: 'Account 101' }, { id: 102, name: 'Account 102' }], pages: 3 })
    const signal = new AbortController().signal

    const targets = await loadSampleTargets(101, { platform: 'openai', search: 'Account' }, signal, fetchPage)

    expect(targets).toHaveLength(101)
    expect(targets.at(-1)).toMatchObject({ id: 101, name: 'Account 101' })
    expect(fetchPage.mock.calls).toEqual([1, 2].map(page => [
      page, 100,
      { platform: 'openai', search: 'Account', group: 'ungrouped', lite: '1', include_scheduler_score: '0' },
      { signal }
    ]))
  })
})
