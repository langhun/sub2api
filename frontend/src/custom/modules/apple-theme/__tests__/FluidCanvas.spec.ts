import { mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import FluidCanvas from '../FluidCanvas.vue'

describe('FluidCanvas responsive rendering', () => {
  let wrapper: VueWrapper | undefined
  let narrow: boolean
  let touchOnly: boolean
  let reducedMotion: boolean
  let reducedTransparency: boolean
  let highContrast: boolean
  let media: EventTarget

  beforeEach(() => {
    narrow = false
    touchOnly = false
    reducedMotion = false
    reducedTransparency = false
    highContrast = false
    media = new EventTarget()
    const evaluate = (query: string) =>
      (query.includes('(max-width: 767px)') && narrow)
      || (query.includes('(hover: none) and (pointer: coarse)') && touchOnly)
      || (query.includes('(prefers-reduced-motion: reduce)') && reducedMotion)
      || (query.includes('(prefers-reduced-transparency: reduce)') && reducedTransparency)
      || (query.includes('(prefers-contrast: more)') && highContrast)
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

  it.each(['narrow viewport', 'touch-only input', 'reduced motion', 'reduced transparency', 'high contrast'])('skips WebGL for %s', (condition) => {
    narrow = condition === 'narrow viewport'
    touchOnly = condition === 'touch-only input'
    reducedMotion = condition === 'reduced motion'
    reducedTransparency = condition === 'reduced transparency'
    highContrast = condition === 'high contrast'
    wrapper = mount(FluidCanvas)

    expect(wrapper.find('canvas').exists()).toBe(false)
    expect(HTMLCanvasElement.prototype.getContext).not.toHaveBeenCalled()
  })

  it('uses the static background if the WebGL context is lost and reinitializes the shader on restore', async () => {
    wrapper = mount(FluidCanvas, { attachTo: document.body })
    await nextTick()
    const canvas = wrapper.get('canvas')
    const lost = new Event('webglcontextlost', { cancelable: true })
    canvas.element.dispatchEvent(lost)
    await nextTick()
    expect(lost.defaultPrevented).toBe(true)
    expect(canvas.isVisible()).toBe(false)

    canvas.element.dispatchEvent(new Event('webglcontextrestored'))
    await nextTick()
    expect(wrapper.get('canvas').isVisible()).toBe(true)
    expect(HTMLCanvasElement.prototype.getContext).toHaveBeenCalledTimes(2)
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
