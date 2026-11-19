<template>
  <canvas
    v-if="!staticAmbient"
    ref="canvasRef"
    data-glass-fluid-canvas
    aria-hidden="true"
    class="absolute inset-0 h-full w-full"
  />
</template>

<script setup lang="ts">
import { ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { attachFluidShader, type FluidParams } from './fluidShader'

// 100% 呆瓜 (api.daigua.icu) 线上生产环境流体参数
const LIGHT_PARAMS: FluidParams = {
  mouseRadius: 0.22,
  mouseStrength: 1.1,
  decay: 0.96,
  distortBoost: 1.35,
  noiseBoost: 0,
  swirlBoost: 0.45,
  speed: 18,
  distortion: 22,
  swirl: 14,
  swirlIterations: 8,
  scale: 0.5,
  rotation: -5,
  proportion: 50,
  softness: 100,
  shapeScale: 10,
  offsetX: 0,
  offsetY: 65,
  // Aqua remains a low-saturation environmental tint; Apple blue owns actions.
  color1: '#70A9A4',
  color2: '#A9D5D0',
  color3: '#E5F2F0',
}

const DARK_PARAMS: FluidParams = {
  mouseRadius: 0.22,
  mouseStrength: 1.1,
  decay: 0.96,
  distortBoost: 1.35,
  noiseBoost: 0,
  swirlBoost: 0.45,
  speed: 18,
  distortion: 22,
  swirl: 14,
  swirlIterations: 8,
  scale: 0.5,
  rotation: -5,
  proportion: 50,
  softness: 100,
  shapeScale: 10,
  offsetX: 0,
  offsetY: 65,
  color1: '#24485D',
  color2: '#356B78',
  color3: '#0C121B',
}

function isDark(): boolean {
  return document.documentElement.classList.contains('dark')
}

const canvasRef = ref<HTMLCanvasElement | null>(null)
// Keep in sync with the static ambient media query in theme.css.
const staticQuery = window.matchMedia('(max-width: 767px), (hover: none) and (pointer: coarse)')
const staticAmbient = ref(staticQuery.matches)

function updateStaticAmbient() {
  staticAmbient.value = staticQuery.matches
}

onMounted(() => {
  if (typeof staticQuery.addEventListener === 'function') staticQuery.addEventListener('change', updateStaticAmbient)
  else staticQuery.addListener?.(updateStaticAmbient)
})

onBeforeUnmount(() => {
  if (typeof staticQuery.removeEventListener === 'function') staticQuery.removeEventListener('change', updateStaticAmbient)
  else staticQuery.removeListener?.(updateStaticAmbient)
})

watch(canvasRef, (canvas, _, onCleanup) => {
  if (!canvas) return

  const initial = isDark() ? DARK_PARAMS : LIGHT_PARAMS
  const handle = attachFluidShader(canvas, initial)

  const observer = new MutationObserver(() => {
    handle.setParams(isDark() ? DARK_PARAMS : LIGHT_PARAMS)
  })
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })

  const media = window.matchMedia('(prefers-color-scheme: dark)')
  const onMediaChange = () => {
    handle.setParams(isDark() ? DARK_PARAMS : LIGHT_PARAMS)
  }
  if (typeof media.addEventListener === 'function') media.addEventListener('change', onMediaChange)
  else media.addListener?.(onMediaChange)

  onCleanup(() => {
    observer.disconnect()
    if (typeof media.removeEventListener === 'function') media.removeEventListener('change', onMediaChange)
    else media.removeListener?.(onMediaChange)
    handle.dispose()
  })
}, { flush: 'post' })
</script>
