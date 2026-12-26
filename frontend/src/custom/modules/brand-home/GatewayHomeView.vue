<template>
  <div class="relative flex min-h-screen flex-col bg-transparent">
    <BrandHomeHeader
      badge="Live"
      :anchors="[
        { label: '网关能力', href: '#gateway-features' },
        { label: '快速接入', href: '#gateway-quickstart' },
        { label: '开始使用', href: '#gateway-cta' },
      ]"
    />

    <main class="relative z-10 flex-1 px-4 py-10 sm:px-6 sm:py-14" data-glass-content>
      <div class="mx-auto max-w-6xl space-y-10">
        <!-- Hero + Live Telemetry Card -->
        <section class="card p-6 sm:p-10 lg:p-12">
          <div class="grid items-center gap-10 lg:grid-cols-[minmax(0,1.08fr)_minmax(0,0.92fr)]">
            <div class="space-y-5">
              <span class="badge badge-primary">统一的 AI 模型接入平台</span>
              <h1 class="text-4xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-5xl lg:text-6xl">
                让每一个想法，<br class="hidden sm:inline" />都有实现的可能
              </h1>
              <p class="max-w-xl text-base leading-relaxed text-gray-600 dark:text-dark-300">
                {{ siteSubtitle }}
              </p>

              <div class="flex flex-wrap items-center gap-3">
                <router-link :to="consolePath" class="btn btn-primary px-6 py-3">
                  立即开始
                  <Icon name="arrowRight" size="sm" :stroke-width="2" />
                </router-link>
                <router-link to="/key-usage" class="btn btn-secondary px-6 py-3">
                  API Key 用量查询
                </router-link>
              </div>

              <!-- Copyable Base URL Bar -->
              <div class="gateway-sub flex flex-wrap items-center justify-between gap-2 rounded-xl px-4 py-2.5">
                <div class="min-w-0">
                  <span class="block text-[11px] font-medium text-gray-500 dark:text-dark-400">API 接入地址</span>
                  <code class="block truncate font-mono text-xs font-semibold text-gray-900 dark:text-white sm:text-sm">{{ baseUrl }}</code>
                </div>
                <button type="button" class="btn btn-secondary btn-xs shrink-0" @click="copyUrl">
                  <Icon :name="urlCopied ? 'check' : 'clipboard'" size="xs" />
                  {{ urlCopied ? '已复制' : '复制地址' }}
                </button>
              </div>
            </div>

            <!-- Live Gateway Status Panel -->
            <div class="gateway-sub rounded-2xl p-5 space-y-4">
              <div class="flex items-center justify-between border-b border-gray-200/60 pb-3 dark:border-dark-700/60">
                <div>
                  <span class="text-xs font-medium text-gray-500 dark:text-dark-400">网关状态 · 控制台</span>
                  <div class="mt-0.5 flex items-center gap-2 text-sm font-semibold text-gray-900 dark:text-white">
                    <span class="h-2 w-2 rounded-full bg-emerald-500"></span>
                    <span>服务正常</span>
                  </div>
                </div>
                <span class="badge badge-success font-mono">LIVE · /v1</span>
              </div>

              <div class="grid grid-cols-3 gap-2.5">
                <div class="card p-3 text-center">
                  <div class="text-lg font-bold tabular-nums text-gray-900 dark:text-white">4+</div>
                  <div class="text-[11px] text-gray-500 dark:text-dark-400">主流模型家族</div>
                </div>
                <div class="card p-3 text-center">
                  <div class="text-lg font-bold tabular-nums text-gray-900 dark:text-white">/v1</div>
                  <div class="text-[11px] text-gray-500 dark:text-dark-400">统一接口</div>
                </div>
                <div class="card p-3 text-center">
                  <div class="text-lg font-bold tabular-nums text-gray-900 dark:text-white">24H</div>
                  <div class="text-[11px] text-gray-500 dark:text-dark-400">线路已优化</div>
                </div>
              </div>

              <div class="space-y-2">
                <div class="flex items-center justify-between text-xs text-gray-500 dark:text-dark-400">
                  <span>支持的主流模型通道</span>
                  <span class="font-mono">Input · Output · Cache</span>
                </div>
                <div class="grid grid-cols-2 gap-2">
                  <div v-for="m in liveModels" :key="m" class="card flex items-center justify-between px-3 py-2 text-xs">
                    <span class="font-semibold text-gray-900 dark:text-white">{{ m }}</span>
                    <span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
                      <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
                      正常
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- Product Capabilities -->
        <section id="gateway-features" class="space-y-5">
          <div>
            <p class="text-xs font-semibold uppercase tracking-widest text-primary-600 dark:text-primary-400">产品能力</p>
            <h2 class="mt-1 text-2xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-3xl">把复杂的模型接入，收进一个接口</h2>
            <p class="mt-1 text-sm text-gray-600 dark:text-dark-400">统一管理模型、密钥与用量，让每一次调用都稳定、清楚、可控。</p>
          </div>
          <div class="grid gap-5 md:grid-cols-3">
            <article class="card p-6">
              <span class="badge badge-primary mb-3">自适应路由</span>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">自动调度，让服务持续在线</h3>
              <p class="mt-2 text-sm leading-relaxed text-gray-600 dark:text-dark-400">多账号池根据实时状态自动分流与切换，不必在多个平台之间反复处理异常。</p>
            </article>
            <article class="card p-6">
              <span class="badge badge-success mb-3">用量明细</span>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">用量和费用，始终清楚</h3>
              <p class="mt-2 text-sm leading-relaxed text-gray-600 dark:text-dark-400">按模型、密钥与时间查看调用趋势和成本，个人开发或团队协作都能轻松核对。</p>
            </article>
            <article class="card p-6">
              <span class="badge badge-gray mb-3">标准 SDK</span>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">熟悉的 SDK，一个接入地址</h3>
              <p class="mt-2 text-sm leading-relaxed text-gray-600 dark:text-dark-400">保留现有开发方式，只需替换接口地址与密钥，就能在同一套代码里切换模型。</p>
            </article>
          </div>
        </section>

        <!-- 3-Step Quickstart + Python / JS Switcher -->
        <section id="gateway-quickstart" class="card p-6 sm:p-8">
          <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
            <div>
              <p class="text-xs font-semibold uppercase tracking-widest text-primary-600 dark:text-primary-400">快速接入</p>
              <h2 class="mt-1 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">三步完成首次调用</h2>
            </div>
            <div class="flex items-center gap-2">
              <div class="tabs inline-flex">
                <button type="button" class="tab" :class="{ 'tab-active': lang === 'python' }" @click="lang = 'python'">Python</button>
                <button type="button" class="tab" :class="{ 'tab-active': lang === 'js' }" @click="lang = 'js'">JavaScript</button>
              </div>
              <button type="button" class="btn btn-secondary btn-sm" @click="copyCode">
                <Icon :name="codeCopied ? 'check' : 'clipboard'" size="xs" />
                {{ codeCopied ? '已复制' : '复制代码' }}
              </button>
            </div>
          </div>

          <div class="grid gap-6 lg:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)]">
            <div class="space-y-3">
              <div v-for="(s, idx) in quickSteps" :key="s.title" class="gateway-sub flex items-start gap-3 rounded-xl p-4">
                <span class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-primary-100 font-mono text-xs font-bold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">{{ idx + 1 }}</span>
                <div>
                  <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ s.title }}</h3>
                  <p class="mt-1 text-xs leading-relaxed text-gray-600 dark:text-dark-400">{{ s.desc }}</p>
                </div>
              </div>
            </div>

            <div class="code-box overflow-x-auto rounded-2xl p-5 font-mono text-xs leading-6 text-slate-200 sm:text-sm">
              <pre class="m-0 bg-transparent p-0 shadow-none">{{ codeSnippet }}</pre>
            </div>
          </div>
        </section>

        <!-- Bottom CTA -->
        <section id="gateway-cta" class="card p-8 text-center sm:p-10">
          <h2 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-3xl">从第一个请求开始，把产品做出来</h2>
          <p class="mx-auto mt-2 max-w-xl text-sm text-gray-600 dark:text-dark-400">创建密钥并复制接入地址，几分钟内完成首次模型调用。</p>
          <div class="mt-6 flex flex-wrap justify-center gap-3">
            <router-link :to="consolePath" class="btn btn-primary px-7 py-3">立即开始</router-link>
            <router-link to="/key-usage" class="btn btn-secondary px-6 py-3">API Key 用量查询</router-link>
          </div>
        </section>
      </div>
    </main>

    <BrandHomeFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAppStore, useAuthStore } from '@/stores'
import BrandHomeHeader from './components/BrandHomeHeader.vue'
import BrandHomeFooter from './components/BrandHomeFooter.vue'
import Icon from '@/components/icons/Icon.vue'

const appStore = useAppStore()
const authStore = useAuthStore()

const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || '智能路由、透明计费、统一接入 — 几分钟即可完成首次模型调用。')
const consolePath = computed(() => (!authStore.isAuthenticated ? '/login' : authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const baseUrl = computed(() => `${typeof window === 'undefined' ? 'https://api.daigua.icu' : window.location.origin}/v1`)

const liveModels = ['Claude', 'GPT', 'Gemini', 'DeepSeek']
const quickSteps = [
  { title: '创建 API 密钥', desc: '登录控制台，为应用选择分组并创建独立密钥。' },
  { title: '配置服务端', desc: '把密钥存到环境变量 OPENAI_API_KEY 中，按示例设置 API 地址。' },
  { title: '验证接入', desc: '运行示例查看可用模型，调用后可在使用记录中实时核对用量与费用。' },
]

const lang = ref<'python' | 'js'>('python')
const urlCopied = ref(false)
const codeCopied = ref(false)

const codeSnippet = computed(() => {
  if (lang.value === 'python') {
    return `from openai import OpenAI\n\nclient = OpenAI(\n    base_url="${baseUrl.value}",\n)\n\nprint(client.models.list().data)`
  }
  return `import OpenAI from "openai";\n\nconst client = new OpenAI({\n  baseURL: "${baseUrl.value}",\n});\n\nconsole.log((await client.models.list()).data);`
})

async function copyUrl() {
  try {
    await navigator.clipboard?.writeText(baseUrl.value)
    urlCopied.value = true
    setTimeout(() => { urlCopied.value = false }, 1800)
  } catch {
    urlCopied.value = false
  }
}

async function copyCode() {
  try {
    await navigator.clipboard?.writeText(codeSnippet.value)
    codeCopied.value = true
    setTimeout(() => { codeCopied.value = false }, 1800)
  } catch {
    codeCopied.value = false
  }
}
</script>

<style scoped>
.gateway-sub {
  background: var(--ui-subglass, rgb(255 255 255 / 56%));
  border: 1px solid var(--ui-border-soft, rgb(29 29 31 / 7%));
}

.code-box {
  background: rgb(16 24 38 / 92%);
  border: 1px solid rgb(255 255 255 / 12%);
  box-shadow: 0 18px 40px rgb(15 23 42 / 22%);
}

.code-box pre {
  background: transparent !important;
  color: inherit !important;
  box-shadow: none !important;
}
</style>
