<template>
  <div class="space-y-6">
    <div class="flex items-start gap-4">
      <div class="flex-1">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
          {{ t('custom.appleTheme.title') }}
        </h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
          {{ t('custom.appleTheme.description') }}
        </p>
      </div>
    </div>

    <div class="space-y-4">
      <!-- Enable Apple Theme Toggle -->
      <div class="flex items-center justify-between">
        <div>
          <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
            {{ t('custom.appleTheme.enableLabel') }}
          </label>
          <p class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('custom.appleTheme.enableDescription') }}
          </p>
        </div>
        <button
          type="button"
          role="switch"
          :aria-checked="form.enable_apple_theme"
          :aria-label="t('custom.appleTheme.enableLabel')"
          :class="[
            'switch',
            'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 dark:focus-visible:ring-offset-dark-800',
            form.enable_apple_theme && 'switch-active'
          ]"
          @click="form.enable_apple_theme = !form.enable_apple_theme"
        >
          <span class="switch-thumb" />
        </button>
      </div>

      <!-- Default Theme Mode -->
      <div v-if="form.enable_apple_theme">
        <label for="apple-theme-default-mode" class="input-label">
          {{ t('custom.appleTheme.defaultModeLabel') }}
        </label>
        <select
          id="apple-theme-default-mode"
          v-model="form.default_theme_mode"
          class="input focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/50"
        >
          <option value="auto">{{ t('custom.appleTheme.modeAuto') }}</option>
          <option value="time">{{ t('custom.appleTheme.modeTime') }}</option>
          <option value="light">{{ t('custom.appleTheme.modeLight') }}</option>
          <option value="dark">{{ t('custom.appleTheme.modeDark') }}</option>
        </select>
        <p class="input-hint">
          {{ t('custom.appleTheme.defaultModeHint') }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'

interface AppleThemeForm {
  enable_apple_theme: boolean
  default_theme_mode: 'light' | 'dark' | 'auto' | 'time'
}

const { t } = useI18n()

const props = defineProps<{ modelValue: AppleThemeForm }>()
const emit = defineEmits<{ 'update:modelValue': [value: AppleThemeForm] }>()
const form = reactive<AppleThemeForm>({ ...props.modelValue })

watch(() => props.modelValue, (value) => {
  Object.assign(form, value)
}, { deep: true })

watch(form, (value) => {
  emit('update:modelValue', { ...value })
}, { deep: true })
</script>
