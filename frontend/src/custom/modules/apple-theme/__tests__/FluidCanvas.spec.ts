import { mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import FluidCanvas from '../FluidCanvas.vue'

describe('FluidCanvas responsive rendering', () => {
  let wrapper: VueWrapper | undefined
  let narrow: boolean
  let touchOnly: boolean
  let media: EventTarget

  beforeEach(() => {
    narrow = false
    touchOnly = false
    media = new EventTarget()
    const evaluate = (query: string) =>
      (query.includes('(max-width: 767px)') && narrow)
      || (query.includes('(hover: none) and (pointer: coarse)') && touchOnly)
    vi.spyOn(window, 'matchMedia').mockImplementation((query) => ({
      media: query,
      get matches() { return evaluate(query) },
      onchange: null,
      addEventListener: media.addEventListener.bind(media),
      removeEventListener: media.removeEventListener.bind(media),
      dispatchEvent: media.dispatchEvent.bind(media),
      addListener: vi.fn(),
      removeListener: vi.fn(),
    }))
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null)
  })

  afterEach(() => {
    wrapper?.unmount()
    wrapper = undefined
    vi.restoreAllMocks()
  })

  it.each(['narrow viewport', 'touch-only input'])('skips WebGL on a %s', (device) => {
    narrow = device === 'narrow viewport'
    touchOnly = device === 'touch-only input'
    wrapper = mount(FluidCanvas)

    expect(wrapper.find('canvas').exists()).toBe(false)
    expect(HTMLCanvasElement.prototype.getContext).not.toHaveBeenCalled()
  })

  it('switches from the desktop canvas to the static background and back on resize', async () => {
    wrapper = mount(FluidCanvas)
    await nextTick()
    expect(wrapper.find('canvas').exists()).toBe(true)
    expect(HTMLCanvasElement.prototype.getContext).toHaveBeenCalledTimes(1)

    narrow = true
    media.dispatchEvent(new Event('change'))
    await nextTick()
    expect(wrapper.find('canvas').exists()).toBe(false)

    narrow = false
    media.dispatchEvent(new Event('change'))
    await nextTick()
    expect(wrapper.find('canvas').exists()).toBe(true)
    expect(HTMLCanvasElement.prototype.getContext).toHaveBeenCalledTimes(2)
  })
})
