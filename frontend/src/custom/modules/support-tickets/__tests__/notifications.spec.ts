import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { SupportTicket, SupportTicketMessage } from '../api'
import {
  findSupportTicketActivities,
  hasNewExternalReplySince,
  latestExternalReplyAt,
  markSupportTicketSeen,
  requestSupportTicketNotificationPermission,
  supportTicketNeedsAttention,
  type SupportTicketBrowserNotificationOptions,
  type SupportTicketSnapshot,
  useSupportTicketBrowserNotifications,
} from '../notifications'

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  localStorage.clear()
})

function notificationHarness(overrides: Partial<SupportTicketBrowserNotificationOptions> = {}) {
  return defineComponent({
    setup() {
      return useSupportTicketBrowserNotifications({
        role: 'user',
        fetchTickets: async () => ({ items: [], total: 0, page: 1, page_size: 20 }),
        fetchTicket: async () => ticket(),
        getTicketPath: (item) => `/tickets/${item.public_id}`,
        getCopy: () => ({ title: 'Ticket reply', body: 'Support replied' }),
        getEnabledCopy: () => ({ title: 'Notifications enabled', body: 'Ticket alerts are ready' }),
        ...overrides,
      })
    },
    template: '<div />',
  })
}

function ticket(overrides: Partial<SupportTicket> = {}): SupportTicket {
  return {
    public_id: 'SUP-0123456789ABCDEF',
    user_id: 7,
    category: 'api',
    subject: 'Request failed',
    status: 'open',
    priority: 'normal',
    last_reply_by: 'user',
    last_activity_at: '2026-08-03T02:00:00Z',
    created_at: '2026-08-03T01:00:00Z',
    updated_at: '2026-08-03T02:00:00Z',
    ...overrides,
  }
}

function message(overrides: Partial<SupportTicketMessage> = {}): SupportTicketMessage {
  return {
    id: 1,
    author_type: 'user',
    message_type: 'reply',
    body: 'Need help',
    created_at: '2026-08-03T02:00:00Z',
    ...overrides,
  }
}

describe('support ticket browser notification activity detection', () => {
  it('requests browser permission from the navigation activation', async () => {
    const requestPermission = vi.fn().mockResolvedValue('granted')
    vi.stubGlobal('Notification', class {
      static permission = 'default'
      static requestPermission = requestPermission
    })

    await expect(requestSupportTicketNotificationPermission()).resolves.toBe('granted')
    expect(requestPermission).toHaveBeenCalledOnce()
  })

  it('enables notifications by default after navigation permission is granted', async () => {
    localStorage.setItem('support-ticket-browser-notifications:user', 'disabled')
    const shown: Array<{ title: string; options?: NotificationOptions }> = []
    const requestPermission = vi.fn().mockImplementation(async () => {
      NotificationStub.permission = 'granted'
      return 'granted'
    })
    class NotificationStub {
      static permission: NotificationPermission = 'default'
      static requestPermission = requestPermission

      onclick: (() => void) | null = null

      constructor(title: string, options?: NotificationOptions) {
        shown.push({ title, options })
      }

      close() {}
    }
    vi.stubGlobal('Notification', NotificationStub)

    const wrapper = mount(notificationHarness())
    await flushPromises()
    await requestSupportTicketNotificationPermission()

    expect(wrapper.vm.enabled).toBe(true)
    expect(wrapper.vm.canNotify).toBe(true)
    expect(localStorage.getItem('support-ticket-browser-notifications:user')).toBe('enabled')
    expect(shown).toEqual([{
      title: 'Notifications enabled',
      options: expect.objectContaining({ body: 'Ticket alerts are ready' }),
    }])
    wrapper.unmount()
  })

  it('shows a confirmation notification when an existing permission is switched on', async () => {
    localStorage.setItem('support-ticket-browser-notifications:user', 'disabled')
    const shown: string[] = []
    class NotificationStub {
      static permission: NotificationPermission = 'granted'
      static requestPermission = vi.fn()

      onclick: (() => void) | null = null

      constructor(title: string) {
        shown.push(title)
      }

      close() {}
    }
    vi.stubGlobal('Notification', NotificationStub)

    const wrapper = mount(notificationHarness())
    await flushPromises()
    await wrapper.vm.toggle()

    expect(wrapper.vm.canNotify).toBe(true)
    expect(shown).toEqual(['Notifications enabled'])
    wrapper.unmount()
  })

  it('preserves an explicit off switch when permission was already granted', async () => {
    localStorage.setItem('support-ticket-browser-notifications:user', 'disabled')
    const requestPermission = vi.fn()
    class NotificationStub {
      static permission: NotificationPermission = 'granted'
      static requestPermission = requestPermission
    }
    vi.stubGlobal('Notification', NotificationStub)

    const wrapper = mount(notificationHarness())
    await flushPromises()
    await requestSupportTicketNotificationPermission()

    expect(wrapper.vm.enabled).toBe(false)
    expect(wrapper.vm.canNotify).toBe(false)
    expect(requestPermission).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('does not repeat a denied browser permission request', async () => {
    const requestPermission = vi.fn()
    vi.stubGlobal('Notification', class {
      static permission = 'denied'
      static requestPermission = requestPermission
    })

    await expect(requestSupportTicketNotificationPermission()).resolves.toBe('denied')
    expect(requestPermission).not.toHaveBeenCalled()
  })

  it('shows a new reply notification while the page is visible', async () => {
    const shown: string[] = []
    class NotificationStub {
      static permission: NotificationPermission = 'granted'
      static requestPermission = vi.fn()

      onclick: (() => void) | null = null

      constructor(title: string) {
        shown.push(title)
      }

      close() {}
    }
    vi.stubGlobal('Notification', NotificationStub)

    const old = ticket()
    const current = ticket({
      last_reply_by: 'admin',
      last_activity_at: '2026-08-03T03:00:00Z',
    })
    const detail = ticket({
      last_reply_by: 'admin',
      last_activity_at: '2026-08-03T03:00:00Z',
      messages: [message({ author_type: 'admin', created_at: '2026-08-03T03:00:00Z' })],
    })
    let items = [old]
    const wrapper = mount(notificationHarness({
      fetchTickets: async () => ({ items, total: items.length, page: 1, page_size: 20 }),
      fetchTicket: async () => detail,
    }))
    await flushPromises()
    items = [current]

    await wrapper.vm.pollNow()

    expect(document.visibilityState).toBe('visible')
    expect(shown).toEqual(['Ticket reply'])
    wrapper.unmount()
  })

  it('delivers an enabled browser notification on the background interval without polling on hide', async () => {
    vi.useFakeTimers()
    let visibility: DocumentVisibilityState = 'visible'
    vi.spyOn(document, 'visibilityState', 'get').mockImplementation(() => visibility)
    const shown: string[] = []
    vi.stubGlobal('Notification', class {
      static permission: NotificationPermission = 'granted'

      constructor(title: string) {
        shown.push(title)
      }
    })
    const replyAt = '2026-08-03T03:00:00Z'
    const current = ticket({ last_reply_by: 'admin', last_activity_at: replyAt })
    const detail = { ...current, messages: [message({ author_type: 'admin', created_at: replyAt })] }
    let items = [ticket()]
    const fetchTickets = vi.fn(async () => ({ items, total: items.length, page: 1, page_size: 20 }))
    const wrapper = mount(notificationHarness({ fetchTickets, fetchTicket: async () => detail }))

    try {
      await flushPromises()
      items = [current]
      visibility = 'hidden'
      document.dispatchEvent(new Event('visibilitychange'))
      await flushPromises()
      expect(fetchTickets).toHaveBeenCalledOnce()
      expect(shown).toEqual([])

      await vi.advanceTimersByTimeAsync(30_000)
      expect(fetchTickets).toHaveBeenCalledTimes(2)
      expect(shown).toEqual(['Ticket reply'])
    } finally {
      wrapper.unmount()
    }
  })

  it('pauses hidden polling without enabled alerts and catches up on return', async () => {
    vi.useFakeTimers()
    let visibility: DocumentVisibilityState = 'visible'
    vi.spyOn(document, 'visibilityState', 'get').mockImplementation(() => visibility)
    vi.stubGlobal('Notification', class {
      static permission: NotificationPermission = 'granted'
    })
    localStorage.setItem('support-ticket-browser-notifications:user', 'disabled')

    let items: SupportTicket[] = []
    const fetchTickets = vi.fn(async () => ({ items, total: items.length, page: 1, page_size: 20 }))
    const wrapper = mount(notificationHarness({ fetchTickets, getAttentionCount: (tickets) => tickets.length }))

    try {
      await flushPromises()
      items = [ticket()]
      visibility = 'hidden'
      document.dispatchEvent(new Event('visibilitychange'))
      await vi.advanceTimersByTimeAsync(60_000)
      expect(fetchTickets).toHaveBeenCalledOnce()
      expect(wrapper.vm.attentionCount).toBe(0)

      visibility = 'visible'
      document.dispatchEvent(new Event('visibilitychange'))
      await flushPromises()
      expect(fetchTickets).toHaveBeenCalledTimes(2)
      expect(wrapper.vm.attentionCount).toBe(1)
    } finally {
      wrapper.unmount()
    }
  })

  it.each(['visible', 'hidden'] as const)('plays a reply sound with browser notifications off when %s', async (visibility) => {
    vi.useFakeTimers()
    const visibilityState = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('visible')
    localStorage.setItem('support-ticket-browser-notifications:user', 'disabled')
    const playSound = vi.fn()
    class NotificationStub {
      static permission: NotificationPermission = 'granted'
      static requestPermission = vi.fn()

      constructor() {}
    }
    vi.stubGlobal('Notification', NotificationStub)

    const old = ticket()
    const current = ticket({
      last_reply_by: 'admin',
      last_activity_at: '2026-08-03T03:00:00Z',
    })
    const detail = ticket({
      last_reply_by: 'admin',
      last_activity_at: '2026-08-03T03:00:00Z',
      messages: [message({ author_type: 'admin', created_at: '2026-08-03T03:00:00Z' })],
    })
    let items = [old]
    const wrapper = mount(notificationHarness({
      fetchTickets: async () => ({ items, total: items.length, page: 1, page_size: 20 }),
      fetchTicket: async () => detail,
      playSound,
    }))
    try {
      await flushPromises()
      items = [current]
      visibilityState.mockReturnValue(visibility)
      if (visibility === 'visible') await wrapper.vm.pollNow()
      else await vi.advanceTimersByTimeAsync(30_000)

      expect(playSound).toHaveBeenCalledOnce()
    } finally {
      wrapper.unmount()
    }
  })

  it('retries a changed ticket when its detail request fails', async () => {
    const shown: string[] = []
    class NotificationStub {
      static permission: NotificationPermission = 'granted'
      static requestPermission = vi.fn()

      onclick: (() => void) | null = null

      constructor(title: string) {
        shown.push(title)
      }

      close() {}
    }
    vi.stubGlobal('Notification', NotificationStub)

    const old = ticket()
    const current = ticket({
      last_reply_by: 'admin',
      last_activity_at: '2026-08-03T03:00:00Z',
    })
    const detail = ticket({
      last_reply_by: 'admin',
      last_activity_at: '2026-08-03T03:00:00Z',
      messages: [message({ author_type: 'admin', created_at: '2026-08-03T03:00:00Z' })],
    })
    let items = [old]
    const fetchTicket = vi.fn()
      .mockRejectedValueOnce(new Error('temporary failure'))
      .mockResolvedValue(detail)
    const wrapper = mount(notificationHarness({
      fetchTickets: async () => ({ items, total: items.length, page: 1, page_size: 20 }),
      fetchTicket,
    }))
    await flushPromises()
    items = [current]

    await wrapper.vm.pollNow()
    await wrapper.vm.pollNow()

    expect(fetchTicket).toHaveBeenCalledTimes(2)
    expect(shown).toEqual(['Ticket reply'])
    wrapper.unmount()
  })

  it('only treats a changed reply from the other side as notification activity', () => {
    const previous = new Map<string, SupportTicketSnapshot>([
      ['SUP-0123456789ABCDEF', {
        publicID: 'SUP-0123456789ABCDEF',
        lastActivityAt: '2026-08-03T02:00:00Z',
        lastReplyBy: 'user',
      }],
    ])

    const supportReply = ticket({
      last_reply_by: 'admin',
      last_activity_at: '2026-08-03T03:00:00Z',
    })
    const ownReply = ticket({
      public_id: 'SUP-OWN',
      last_reply_by: 'user',
      last_activity_at: '2026-08-03T03:00:00Z',
    })

    expect(findSupportTicketActivities(previous, [supportReply, ownReply], 'user')).toEqual([supportReply])
    expect(findSupportTicketActivities(previous, [supportReply], 'admin')).toEqual([])
    expect(findSupportTicketActivities(new Map(), [ownReply], 'admin')).toEqual([ownReply])
  })

  it('does not repeat a notification when activity timestamp is unchanged', () => {
    const current = ticket({ last_reply_by: 'admin' })
    const previous = new Map<string, SupportTicketSnapshot>([
      [current.public_id, {
        publicID: current.public_id,
        lastActivityAt: current.last_activity_at,
        lastReplyBy: current.last_reply_by,
      }],
    ])

    expect(findSupportTicketActivities(previous, [current], 'user')).toEqual([])
  })

  it('ignores internal notes when resolving the latest external reply', () => {
    const detail = ticket({
      messages: [
        message({ id: 1, author_type: 'user', created_at: '2026-08-03T02:00:00Z' }),
        message({ id: 2, author_type: 'admin', created_at: '2026-08-03T03:00:00Z' }),
        message({ id: 3, author_type: 'admin', message_type: 'internal_note', created_at: '2026-08-03T04:00:00Z' }),
      ],
    })

    expect(latestExternalReplyAt(detail, 'user')).toBe('2026-08-03T03:00:00Z')
    expect(latestExternalReplyAt(detail, 'admin')).toBe('2026-08-03T02:00:00Z')
  })

  it('filters status-only activity by comparing the latest external reply timestamp', () => {
    const previous: SupportTicketSnapshot = {
      publicID: 'SUP-0123456789ABCDEF',
      lastActivityAt: '2026-08-03T03:00:00Z',
      lastReplyBy: 'admin',
    }
    const statusOnly = ticket({
      last_reply_by: 'admin',
      last_activity_at: '2026-08-03T04:00:00Z',
      messages: [
        message({ author_type: 'admin', created_at: '2026-08-03T03:00:00Z' }),
        message({ id: 2, author_type: 'admin', message_type: 'internal_note', created_at: '2026-08-03T04:00:00Z' }),
      ],
    })
    const reply = ticket({
      last_reply_by: 'admin',
      last_activity_at: '2026-08-03T04:00:00Z',
      messages: [message({ author_type: 'admin', created_at: '2026-08-03T04:00:00Z' })],
    })

    expect(hasNewExternalReplySince(statusOnly, previous, 'user')).toBe(false)
    expect(hasNewExternalReplySince(reply, previous, 'user')).toBe(true)
    expect(hasNewExternalReplySince(statusOnly, undefined, 'user')).toBe(false)
    expect(hasNewExternalReplySince(reply, undefined, 'user')).toBe(true)
  })

  it('clears attention after viewing and restores it only for newer activity', () => {
    const waitingUser = ticket({ status: 'waiting_user', last_reply_by: 'admin' })
    const waitingAdmin = ticket({ public_id: 'SUP-ADMIN', status: 'open', last_reply_by: 'user' })

    expect(supportTicketNeedsAttention('user', waitingUser)).toBe(true)
    expect(supportTicketNeedsAttention('admin', waitingAdmin)).toBe(true)

    markSupportTicketSeen('user', waitingUser)
    markSupportTicketSeen('admin', waitingAdmin)

    expect(supportTicketNeedsAttention('user', waitingUser)).toBe(false)
    expect(supportTicketNeedsAttention('admin', waitingAdmin)).toBe(false)
    expect(supportTicketNeedsAttention('admin', waitingUser)).toBe(false)

    expect(supportTicketNeedsAttention('user', {
      ...waitingUser,
      last_activity_at: '2026-08-03T03:00:00Z',
    })).toBe(true)
  })

  it('refreshes the attention count immediately when a ticket is viewed', async () => {
    const pending = ticket({ status: 'waiting_user', last_reply_by: 'admin' })
    const wrapper = mount(notificationHarness({
      fetchTickets: async () => ({ items: [pending], total: 1, page: 1, page_size: 100 }),
      getAttentionCount: (tickets) => tickets.filter((item) => supportTicketNeedsAttention('user', item)).length,
    }))
    await flushPromises()
    expect(wrapper.vm.attentionCount).toBe(1)

    markSupportTicketSeen('user', pending)
    await flushPromises()

    expect(wrapper.vm.attentionCount).toBe(0)
    wrapper.unmount()
  })
})
