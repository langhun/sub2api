<template>
  <canvas
    v-if="!staticAmbient"
    v-show="!contextLost"
    ref="canvasRef"
    data-glass-fluid-canvas
    aria-hidden="true"
    class="absolute inset-0 h-full w-full"
    @webglcontextlost.prevent="contextLost = true"
    @webglcontextrestored="contextLost = false"
  />
</template>

<script setup lang="ts">
import { ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { attachFluidShader, type FluidParams } from './fluidShader'
import { useTheme } from './useTheme'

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

const { effectiveMode } = useTheme()
const canvasRef = ref<HTMLCanvasElement | null>(null)
const contextLost = ref(false)
// Keep in sync with the static ambient media query in theme.css.
const staticQuery = window.matchMedia(
  '(max-width: 767px), (hover: none) and (pointer: coarse), (prefers-reduced-motion: reduce), (prefers-reduced-transparency: reduce), (prefers-contrast: more)',
)
const staticAmbient = ref(staticQuery.matches)

function updateStaticAmbient() {
  if (staticQuery.matches) contextLost.value = false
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

const palette = (mode: 'light' | 'dark') => mode === 'dark' ? DARK_PARAMS : LIGHT_PARAMS
watch([canvasRef, contextLost], ([canvas, lost], _, onCleanup) => {
  if (!canvas || lost) return
  const handle = attachFluidShader(canvas, palette(effectiveMode.value))
  const stopPaletteWatch = watch(effectiveMode, mode => handle.setParams(palette(mode)))
  onCleanup(() => {
    stopPaletteWatch()
    handle.dispose()
  })
}, { flush: 'post' })
</script>
