<template>
  <div>
    <label class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-300">
      {{ localText('默认首页', 'Default homepage') }}
    </label>
    <select v-model="form.default_homepage" class="input">
      <option value="default">{{ localText('默认液态玻璃首页 (/home)', 'Default Liquid Glass (/home)') }}</option>
      <option value="pixel">{{ localText('像素网格玻璃首页 (/Pixel)', 'Pixel Glass (/Pixel)') }}</option>
      <option value="editorial">{{ localText('编辑排版技术首页 (/Editorial)', 'Editorial Spec (/Editorial)') }}</option>
      <option value="portal">{{ localText('企业门户控制面首页 (/Portal)', 'Control Plane Portal (/Portal)') }}</option>
      <option value="gateway">{{ localText('实时网关状态首页 (/Gateway)', 'Live Gateway Telemetry (/Gateway)') }}</option>
      <option value="showcase">{{ localText('模型目录与接入首页 (/Showcase)', 'Model Showcase (/Showcase)') }}</option>
      <option value="dino">{{ localText('Dino 跑酷彩蛋页 (/Dino)', 'Dino Runner (/Dino)') }}</option>
      <option value="random">{{ localText('随机切换首页（每次访问 / 随机进入以上候选）', 'Random Homepage (pick randomly on each / visit)') }}</option>
    </select>
    <p class="mt-1.5 text-xs text-gray-500 dark:text-gray-400">
      {{
        localText(
          '访问根路径 / 时使用的首页；所有候选页始终可通过 /home、/Pixel、/Editorial、/Portal、/Gateway、/Showcase 与 /Dino 直接预览。',
          'Selects the landing page shown at /. Every candidate remains directly reachable at /home, /Pixel, /Editorial, /Portal, /Gateway, /Showcase, and /Dino.',
        )
      }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { BrandHomeSettings } from '../settings'

const props = defineProps<{ modelValue: BrandHomeSettings }>()
const emit = defineEmits<{ 'update:modelValue': [value: BrandHomeSettings] }>()
const { locale } = useI18n()
const form = reactive<BrandHomeSettings>({ ...props.modelValue })

function localText(zh: string, en: string): string {
  return locale.value.startsWith('zh') ? zh : en
}

watch(() => props.modelValue, (value) => Object.assign(form, value), { deep: true })
watch(form, (value) => emit('update:modelValue', { ...value }), { deep: true })
</script>
