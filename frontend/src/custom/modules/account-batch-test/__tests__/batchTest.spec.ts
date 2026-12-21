import { afterEach, describe, expect, it, vi } from 'vitest'
import { adminAPI } from '@/api/admin'
import { loadBatchTestModel, loadSampleTargets, readAccountTest, runBatchTests, runWithConcurrency } from '../batchTest'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('account batch test', () => {
  it('reads split SSE chunks and uses the same admin request contract as the single account test', async () => {
    const encode = new TextEncoder()
    const frames = encode.encode(
      'data: {"type":"test_start","model":"模型"}\r\n\r\n' +
      'data: {"type":"test_complete","success":true}'
    )
    const split = frames.indexOf(0xe6) + 1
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
      status: 'success', model: '模型'
    })
    expect(fetchTest).toHaveBeenCalledWith(expect.stringMatching(/\/admin\/accounts\/41\/test$/), expect.objectContaining({
      method: 'POST',
      headers: expect.objectContaining({ 'X-Admin-UI-Request': '1' }),
      body: '{"model_id":"","batch":true}',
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
      .mockResolvedValueOnce(stream('data: {"type":"error","code":"invalidAccount","error":"upstream returned 401"}\n\n'))
      .mockResolvedValueOnce(stream('data: {"type":"content","text":"hi"}\n\n')))
    const signal = new AbortController().signal

    await expect(readAccountTest(1, 'model', signal)).resolves.toMatchObject({
      status: 'failed', code: 'invalidAccount', message: 'upstream returned 401'
    })
    await expect(readAccountTest(2, 'model', signal)).resolves.toMatchObject({
      status: 'failed', code: 'incompleteStream'
    })
  })

  it('distinguishes an expired admin session from an upstream account failure', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 401 }))
    await expect(readAccountTest(22, '', new AbortController().signal)).resolves.toMatchObject({
      status: 'failed', code: 'sessionExpired', phase: 'test'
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
      status: 'failed', code: 'incompleteStream'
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

  it('skips probes for accounts with only media or wildcard models', async () => {
    const models = ['gpt-image-2', 'provider/*', 'image-alias'].map(id => ({ id, display_name: id, type: 'model', created_at: '' }))
    vi.spyOn(adminAPI.accounts, 'getBatchTestModels').mockResolvedValue({ models, excluded_model_ids: ['image-alias'] })
    const fetchTest = vi.fn()
    vi.stubGlobal('fetch', fetchTest)

    await expect(loadBatchTestModel({ id: 1, name: 'Media' }, new AbortController().signal)).resolves.toMatchObject({
      status: 'failed', code: 'noTestModel', phase: 'models'
    })
    expect(fetchTest).not.toHaveBeenCalled()
  })

  it('loads further catalogs while probes are busy and cancels ready probes before dispatch', async () => {
    const targets = Array.from({ length: 10 }, (_, index) => ({ id: index + 1, name: `Account ${index + 1}` }))
    const getModels = vi.spyOn(adminAPI.accounts, 'getBatchTestModels').mockImplementation(async id => ({
      models: [{ id: `model-${id}`, display_name: `Model ${id}`, type: 'model', created_at: '' }],
      excluded_model_ids: []
    }))
    let release!: () => void
    const gate = new Promise<void>(resolve => { release = resolve })
    const fetchTest = vi.fn(async () => {
      await gate
      return new Response('data: {"type":"test_complete","success":true}\n\n')
    })
    vi.stubGlobal('fetch', fetchTest)
    const controller = new AbortController()
    const progress = { reading: vi.fn(), modelReady: vi.fn(), testing: vi.fn(), finished: vi.fn() }
    const run = runBatchTests(targets, controller.signal, progress)

    await vi.waitFor(() => expect(progress.modelReady).toHaveBeenCalledWith(10, 'model-10'))
    expect(getModels).toHaveBeenCalledTimes(10)
    expect(fetchTest).toHaveBeenCalledTimes(6)
    controller.abort()
    release()
    await run
    expect(fetchTest).toHaveBeenCalledTimes(6)
    expect(progress.finished).not.toHaveBeenCalled()
  })

  it('does not use an unclassified stream error as display text', async () => {
    const response = new Response('data: {"type":"error","error":"raw upstream response"}\n\n')
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response))

    const result = await readAccountTest(1, 'model', new AbortController().signal)
    expect(result).toMatchObject({ status: 'failed', code: 'other' })
    expect(result).not.toHaveProperty('message', 'raw upstream response')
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
