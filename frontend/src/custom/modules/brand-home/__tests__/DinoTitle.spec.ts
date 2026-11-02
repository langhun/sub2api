import { afterEach, describe, expect, it, vi } from 'vitest'
import { Runner } from '../chromiumDino/offline'

afterEach(() => {
  Runner.disposeInstance()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('embedded Dino title', () => {
  it('游戏完成初始化后保留路由设置的标题，不追加空白或游戏名称', () => {
    document.title = 'DaiGua'
    document.body.innerHTML = `
      <section class="runner"><span class="icon-offline"></span></section>
      <img id="offline-resources-1x"><img id="offline-resources-2x">
      <template id="audio-resources">
        <audio id="offline-sound-press"></audio><audio id="offline-sound-hit"></audio><audio id="offline-sound-reached"></audio>
      </template>`
    const context = {
      fill: vi.fn(), drawImage: vi.fn(), clearRect: vi.fn(),
      save: vi.fn(), restore: vi.fn(), scale: vi.fn(), translate: vi.fn(),
    }
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(context as unknown as CanvasRenderingContext2D)
    vi.stubGlobal('requestAnimationFrame', vi.fn().mockReturnValue(1))
    vi.stubGlobal('cancelAnimationFrame', vi.fn())
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('audio unavailable in test')))
    vi.stubGlobal('AudioContext', class {
      resume() { return Promise.resolve() }
      close() { return Promise.resolve() }
    })

    Runner.initializeInstance('.runner')

    expect(document.querySelector('.runner-canvas')).not.toBeNull()
    expect(document.title).toBe('DaiGua')
  })
})
