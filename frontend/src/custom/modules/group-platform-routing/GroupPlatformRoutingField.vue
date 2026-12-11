<template>
  <div class="flex items-start justify-between gap-4 border-t pt-4">
    <div>
      <label class="input-label" :for="`group-platform-routing-${groupId}`">{{ copy.title }}</label>
      <p class="input-hint">{{ copy.hint }}</p>
      <p v-if="error" class="mt-1 text-sm text-red-600" role="alert">{{ error }}</p>
    </div>
    <input
      :id="`group-platform-routing-${groupId}`"
      :checked="enabled"
      :disabled="busy || !loaded"
      type="checkbox"
      class="mt-1 h-4 w-4 shrink-0 rounded border-gray-300 text-primary-600"
      @change="save"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { listCrossPlatformGroupIds, setCrossPlatformGroupEnabled } from './api'

const props = defineProps<{ groupId: number }>()
const { locale } = useI18n()
const copy = computed(() => locale?.value?.startsWith('zh')
  ? {
      title: '跨平台调度',
      hint: '开启后，使用此分组的 Key 可发现并调用组内 OpenAI 账号提供的文本模型。此开关单独保存。',
      loadFailed: '无法读取跨平台调度设置，请重新打开分组编辑。',
      saveFailed: '跨平台调度设置保存失败，请重试。'
    }
  : {
      title: 'Cross-platform routing',
      hint: 'Let this group’s keys discover and call text models from its OpenAI accounts. This setting saves separately.',
      loadFailed: 'Could not load cross-platform routing. Reopen the group editor to retry.',
      saveFailed: 'Could not save cross-platform routing. Try again.'
    })

const enabled = ref(false)
const loaded = ref(false)
const busy = ref(false)
const error = ref('')

onMounted(async () => {
  try {
    enabled.value = (await listCrossPlatformGroupIds()).includes(props.groupId)
    loaded.value = true
  } catch {
    error.value = copy.value.loadFailed
  }
})

async function save(event: Event) {
  const input = event.target as HTMLInputElement
  const requested = input.checked
  input.checked = enabled.value
  busy.value = true
  error.value = ''
  try {
    enabled.value = await setCrossPlatformGroupEnabled(props.groupId, requested)
  } catch {
    error.value = copy.value.saveFailed
  } finally {
    busy.value = false
  }
}
</script>
