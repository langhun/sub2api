<template>
  <component
    v-for="extension in customAccountFormExtensions"
    :is="extension.component"
    :key="extension.id"
    :mode="mode"
    :account="account"
    :model-value="modelValue[extension.id]"
    @update:model-value="update(extension.id, $event)"
  />
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { customAccountFormExtensions, type CustomAccountFormValues } from '@/custom/registry'
import type { Account } from '@/types'

const props = defineProps<{ mode: 'create' | 'edit' | 'bulk'; modelValue: CustomAccountFormValues; account?: Account }>()
const emit = defineEmits<{ (event: 'update:modelValue', value: CustomAccountFormValues): void }>()

function update(id: string, value: unknown) {
  emit('update:modelValue', { ...props.modelValue, [id]: value })
}

watch(() => props.account?.id, () => {
  if (!props.account) return
  for (const extension of customAccountFormExtensions) {
    if (!extension.loadValues) continue
    update(extension.id, extension.loadValues(props.account))
  }
}, { immediate: true })
</script>
