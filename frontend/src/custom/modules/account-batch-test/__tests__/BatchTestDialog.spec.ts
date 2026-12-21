import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { adminAPI } from '@/api/admin'
import AccountBatchTestActions from '../AccountBatchTestActions.vue'
import { accountBatchTestAdminLocales } from '../locales'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('one-click account testing', () => {
  it('discovers each model, starts without a selection and filters mixed outcomes with counts', async () => {
    const targets = ['正常账号', '失效账号', '限流账号', '额度用尽账号', '没有模型的账号', '目录异常账号', '未知错误账号']
      .map((name, index) => ({ id: index + 1, name, platform: 'openai' }))
    const catalog = (id: number) => ({
      models: [{ id: `model-${id}`, display_name: `Model ${id}`, type: 'model', created_at: '' }],
      excluded_model_ids: [] as string[]
    })
    let resolveFirst!: (models: ReturnType<typeof catalog>) => void
    const firstCatalog = new Promise<ReturnType<typeof catalog>>(resolve => { resolveFirst = resolve })
    const getModels = vi.spyOn(adminAPI.accounts, 'getBatchTestModels').mockImplementation(async id => {
      if (id === 1) return firstCatalog
      if (id === 5) return { models: [], excluded_model_ids: [] }
      if (id === 6) throw { status: 502, reason: 'modelLookupFailed', message: '目录暂时不可用' }
      return catalog(id)
    })
    const errors: Record<number, [string, string]> = {
      2: ['invalidAccount', '凭证已过期'],
      3: ['rateLimited', 'Upstream returned 429'],
      4: ['quotaExhausted', 'Upstream returned 429 with insufficient quota'],
      7: ['other', '代理返回意外状态 token=***']
    }
    const testedModels = new Map<number, string>()
    const fetchTest = vi.fn(async (url: string, init: RequestInit) => {
      const account = Number(url.match(/\/accounts\/(\d+)\/test$/)?.[1])
      const body = JSON.parse(String(init.body))
      expect(body.batch).toBe(true)
      testedModels.set(account, body.model_id)
      const failure = errors[account]
      const event = failure
        ? { type: 'error', code: failure[0], error: failure[1] }
        : { type: 'test_complete', success: true }
      return new Response(`data: ${JSON.stringify(event)}\n\n`)
    })
    vi.stubGlobal('fetch', fetchTest)
    const i18n = createI18n({
      legacy: false,
      locale: 'zh',
      messages: { zh: { admin: accountBatchTestAdminLocales.zh, common: { close: '关闭' } } }
    })
    const wrapper = mount(AccountBatchTestActions, {
      props: { selectedIds: [], visibleAccounts: targets },
      global: {
        plugins: [createPinia(), i18n],
        stubs: { BaseDialog: { template: '<section role="dialog"><slot /><slot name="footer" /></section>' } }
      }
    })
    try {
      expect(wrapper.get('button').text()).toBe('一键测试本页')
      await wrapper.get('button').trigger('click')
      await vi.waitFor(() => expect(getModels).toHaveBeenCalledTimes(7))
      expect(wrapper.get('[role="dialog"]').text()).toContain('读取模型中')
      expect(wrapper.get('[role="dialog"]').find('select').exists()).toBe(false)
      expect(testedModels.has(2)).toBe(true)
      expect(testedModels.has(1)).toBe(false)

      resolveFirst(catalog(1))
      await flushPromises()
      const dialog = wrapper.get('[role="dialog"]')
      expect(dialog.text()).toContain('已完成 7 / 7')
      expect(dialog.text()).toContain('本页 7 个账号')
      expect(testedModels).toEqual(new Map([1, 2, 3, 4, 7].map(id => [id, `model-${id}`])))
      expect(dialog.text()).toContain('失败 6')

      for (const [filter, name] of [
        ['通过', '正常账号'], ['账号失效', '失效账号'], ['临时限流', '限流账号'],
        ['额度耗尽', '额度用尽账号'], ['没有模型', '没有模型的账号'],
        ['读取模型失败', '目录异常账号'], ['其他错误', '未知错误账号']
      ]) {
        const button = dialog.findAll('button').find(item => item.text() === `${filter} 1`)
        expect(button, filter).toBeDefined()
        await button!.trigger('click')
        expect(button!.attributes('aria-pressed')).toBe('true')
        const rows = dialog.findAll('li')
        expect(rows).toHaveLength(1)
        expect(rows[0].text()).toContain(name)
      }
      expect(dialog.get('li').text()).toContain('token=***')
    } finally {
      wrapper.unmount()
    }
  })
})
