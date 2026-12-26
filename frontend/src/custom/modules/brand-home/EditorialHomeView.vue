<template>
  <div class="relative flex min-h-screen flex-col bg-transparent">
    <BrandHomeHeader
      badge="Editorial"
      :anchors="[
        { label: '协议与架构', href: '#editorial-arch' },
        { label: '客户端配置', href: '#editorial-clients' },
        { label: '快速开始', href: '#editorial-cta' },
      ]"
    />

    <main class="relative z-10 flex-1 px-4 py-10 sm:px-6 sm:py-14" data-glass-content>
      <div class="mx-auto max-w-6xl space-y-10">
        <!-- FIG. 01: Editorial Hero + Endpoint & Client Ribbon -->
        <section class="card p-6 sm:p-10 lg:p-14">
          <div class="mb-6 flex flex-wrap items-center justify-between gap-3 border-b border-gray-200/60 pb-4 font-mono text-xs text-gray-500 dark:border-dark-700/60 dark:text-dark-400">
            <span>FIG. 01 / MULTI-MODEL GATEWAY</span>
            <span class="badge badge-success">ONLINE · NATIVE PASS-THROUGH</span>
          </div>

          <div class="grid gap-10 lg:grid-cols-[minmax(0,1.25fr)_minmax(0,0.75fr)] lg:items-end">
            <div>
              <h1 class="text-5xl font-semibold tracking-tight text-gray-900 dark:text-white sm:text-6xl lg:text-7xl">
                {{ siteName }}
              </h1>
              <p class="mt-5 max-w-2xl text-base leading-relaxed text-gray-600 dark:text-dark-300 sm:text-lg">
                {{ siteSubtitle }}
              </p>
              <div class="mt-8 flex flex-wrap items-center gap-3">
                <router-link :to="consolePath" class="btn btn-primary px-6 py-3">
                  获取 API Key
                  <Icon name="arrowRight" size="sm" :stroke-width="2" />
                </router-link>
                <a href="#editorial-clients" class="btn btn-secondary px-6 py-3">
                  查看客户端配置
                </a>
                <router-link to="/key-usage" class="btn btn-ghost px-4 py-3">
                  查询 Key 用量
                </router-link>
              </div>
            </div>

            <div class="space-y-4">
              <div class="sub-panel rounded-2xl p-4">
                <p class="mb-2.5 font-mono text-[11px] font-semibold uppercase tracking-widest text-gray-500 dark:text-dark-400">
                  // ENDPOINTS
                </p>
                <div class="flex flex-wrap gap-1.5">
                  <span v-for="ep in endpoints" :key="ep" class="badge badge-gray font-mono text-[11px]">{{ ep }}</span>
                </div>
              </div>
              <div class="sub-panel rounded-2xl p-4">
                <p class="mb-2.5 font-mono text-[11px] font-semibold uppercase tracking-widest text-gray-500 dark:text-dark-400">
                  // CLIENTS
                </p>
                <div class="flex flex-wrap gap-1.5">
                  <span v-for="c in ['CLAUDE CODE', 'CODEX CLI', 'GEMINI CLI', 'OPENCODE']" :key="c" class="badge badge-primary font-mono text-[11px]">{{ c }}</span>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- FIG. 02: Numbered Architecture Grid + Interactive Client Config -->
        <section id="editorial-arch" class="space-y-6">
          <div class="flex flex-wrap items-end justify-between gap-4">
            <div>
              <p class="font-mono text-xs font-semibold tracking-widest text-primary-600 dark:text-primary-400">FIG. 02 / 快速接入与架构</p>
              <h2 class="mt-1 text-2xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-3xl">
                一套密钥，接入你常用的全部客户端。
              </h2>
              <p class="mt-2 max-w-2xl text-sm text-gray-600 dark:text-dark-400">
                无需反复配置多个订阅账号与代理，替换 Base URL 与 API Key 即可直接切换主流模型。
              </p>
            </div>
            <div class="flex flex-wrap gap-2">
              <a :href="docUrl" target="_blank" rel="noopener noreferrer" class="btn btn-secondary btn-sm">新手教程 →</a>
              <router-link to="/model-plaza" class="btn btn-secondary btn-sm">浏览模型广场 →</router-link>
            </div>
          </div>

          <div class="grid gap-5 md:grid-cols-3">
            <article v-for="pillar in pillars" :key="pillar.num" class="card p-6">
              <div class="mb-4 font-mono text-xs font-bold text-primary-600 dark:text-primary-400">{{ pillar.num }}</div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ pillar.title }}</h3>
              <p class="mt-2 text-sm leading-relaxed text-gray-600 dark:text-dark-400">{{ pillar.desc }}</p>
            </article>
          </div>
        </section>

        <!-- Interactive Client Snippet Panel -->
        <section id="editorial-clients" class="card p-6 sm:p-8">
          <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
            <div class="tabs inline-flex flex-wrap">
              <button
                v-for="tab in clientTabs"
                :key="tab.id"
                type="button"
                class="tab"
                :class="{ 'tab-active': activeClient === tab.id }"
                @click="activeClient = tab.id"
              >
                {{ tab.label }}
              </button>
            </div>
            <button type="button" class="btn btn-secondary btn-sm" @click="copySnippet">
              <Icon :name="copied ? 'check' : 'clipboard'" size="xs" />
              {{ copied ? '已复制配置' : '复制配置' }}
            </button>
          </div>

          <div class="code-box overflow-x-auto rounded-2xl p-5 font-mono text-xs leading-6 text-slate-200 sm:text-sm">
            <pre class="m-0 bg-transparent p-0 shadow-none">{{ currentSnippet }}</pre>
          </div>

          <div class="mt-4 flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-dark-400">
            <span class="font-medium">支持原生协议直通：</span>
            <span v-for="ep in endpoints.slice(0, 4)" :key="ep" class="badge badge-gray font-mono text-[11px]">{{ ep }}</span>
          </div>
        </section>

        <!-- FIG. 03: Bottom CTA -->
        <section id="editorial-cta" class="card p-8 sm:p-12">
          <p class="font-mono text-xs font-semibold tracking-widest text-primary-600 dark:text-primary-400">FIG. 03 / START</p>
          <div class="mt-3 flex flex-col items-start justify-between gap-6 sm:flex-row sm:items-end">
            <div>
              <h2 class="text-3xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-4xl">从一个密钥开始。</h2>
              <p class="mt-2 text-sm text-gray-600 dark:text-dark-400">注册即可创建密钥，按量付费，随时停用。</p>
            </div>
            <div class="flex flex-wrap gap-3">
              <router-link :to="consolePath" class="btn btn-primary px-6 py-3">
                获取 API Key
                <Icon name="arrowRight" size="sm" :stroke-width="2" />
              </router-link>
              <router-link to="/model-plaza" class="btn btn-secondary px-6 py-3">
                模型广场 →
              </router-link>
            </div>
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
import { resolveSiteName } from '@/custom/branding'
import { sanitizeUrl } from '@/utils/url'
import BrandHomeHeader from './components/BrandHomeHeader.vue'
import BrandHomeFooter from './components/BrandHomeFooter.vue'
import Icon from '@/components/icons/Icon.vue'

const appStore = useAppStore()
const authStore = useAuthStore()

const siteName = computed(() => resolveSiteName(appStore.cachedPublicSettings?.site_name || appStore.siteName))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || '多模型原生协议 API 网关，一套密钥统一接入主流客户端。')
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || '/docs'))
const consolePath = computed(() => (!authStore.isAuthenticated ? '/login' : authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const origin = computed(() => (typeof window === 'undefined' ? 'https://api.daigua.icu' : window.location.origin))

const endpoints = ['/v1/messages', '/v1/responses', '/v1/chat/completions', '/v1beta/models', '/v1/images/generations']

const pillars = [
  { num: '01', title: '多协议原样转发', desc: '原生兼容 Messages、Responses、Chat Completions 与 Gemini 协议，零转译损耗。' },
  { num: '02', title: '多号池智能调度', desc: '自动负载均衡与异常切换，单账号限流不中断长会话与批量任务。' },
  { num: '03', title: '实时透明计量', desc: '按实际 Token 与缓存命中精确核算，支持独立 Key 用量查询与配额上限。' },
]

const clientTabs = [
  { id: 'claude', label: 'Claude Code' },
  { id: 'codex', label: 'Codex CLI' },
  { id: 'gemini', label: 'Gemini CLI' },
  { id: 'curl', label: 'cURL' },
] as const

const activeClient = ref<(typeof clientTabs)[number]['id']>('claude')
const copied = ref(false)

const currentSnippet = computed(() => {
  const base = origin.value
  if (activeClient.value === 'claude') {
    return `export ANTHROPIC_BASE_URL="${base}"\nexport ANTHROPIC_AUTH_TOKEN="sk-your-api-key"\nclaude`
  }
  if (activeClient.value === 'codex') {
    return `export OPENAI_BASE_URL="${base}/v1"\nexport OPENAI_API_KEY="sk-your-api-key"\ncodex`
  }
  if (activeClient.value === 'gemini') {
    return `export GEMINI_API_BASE="${base}"\nexport GEMINI_API_KEY="sk-your-api-key"\ngemini`
  }
  return `curl -X POST "${base}/v1/messages" \\\n  -H "x-api-key: sk-your-api-key" \\\n  -H "Content-Type: application/json" \\\n  -d '{"model":"claude-sonnet-4","max_tokens":512,"messages":[{"role":"user","content":"Hello"}]}'`
})

async function copySnippet() {
  try {
    await navigator.clipboard?.writeText(currentSnippet.value)
    copied.value = true
    setTimeout(() => { copied.value = false }, 1800)
  } catch {
    copied.value = false
  }
}
</script>

<style scoped>
.sub-panel {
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
