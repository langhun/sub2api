<template>
  <div class="relative flex min-h-screen flex-col bg-transparent">
    <BrandHomeHeader
      badge="Showcase"
      :anchors="[
        { label: '价格与模型', href: '#showcase-models' },
        { label: '核心能力', href: '#showcase-features' },
        { label: '三步接入', href: '#showcase-steps' },
      ]"
    />

    <main class="relative z-10 flex-1 px-4 py-10 sm:px-6 sm:py-14" data-glass-content>
      <div class="mx-auto max-w-6xl space-y-10">
        <!-- Hero + Config Snippet -->
        <section class="card p-6 sm:p-10 lg:p-12">
          <div class="grid items-center gap-10 lg:grid-cols-[minmax(0,1.02fr)_minmax(0,0.98fr)]">
            <div class="space-y-5">
              <span class="badge badge-primary">统一 AI 接入层</span>
              <h1 class="text-4xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-5xl lg:text-6xl">
                一个 Key。<br />接住所有模型。
              </h1>
              <p class="max-w-xl text-base leading-relaxed text-gray-600 dark:text-dark-300">
                Claude、GPT、Gemini、Grok、DeepSeek —— 同一个地址，同一把密钥。换掉 Base URL，原有代码一行不用改。
              </p>
              <div class="flex flex-wrap items-center gap-3">
                <router-link :to="consolePath" class="btn btn-primary px-6 py-3">
                  免费开始
                  <Icon name="arrowRight" size="sm" :stroke-width="2" />
                </router-link>
                <a href="#showcase-models" class="btn btn-secondary px-6 py-3">查看模型目录</a>
              </div>
              <p class="text-xs text-gray-500 dark:text-dark-400">
                无需复杂配置 · 余额长期有效 · 原生兼容 OpenAI / Anthropic / Gemini 协议
              </p>
            </div>

            <!-- Interactive Config Example Card -->
            <div class="showcase-sub rounded-2xl p-4 sm:p-5 space-y-3">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="tabs inline-flex">
                  <button
                    v-for="tab in configTabs"
                    :key="tab.id"
                    type="button"
                    class="tab px-3 py-1.5 text-xs"
                    :class="{ 'tab-active': activeConfig === tab.id }"
                    @click="activeConfig = tab.id"
                  >
                    {{ tab.label }}
                  </button>
                </div>
                <button type="button" class="btn btn-secondary btn-xs" @click="copyConfig">
                  <Icon :name="copied ? 'check' : 'clipboard'" size="xs" />
                  {{ copied ? '已复制' : '复制配置' }}
                </button>
              </div>

              <div class="code-box overflow-x-auto rounded-xl p-4 font-mono text-xs leading-6 text-slate-200">
                <pre class="m-0 bg-transparent p-0 shadow-none">{{ configSnippet }}</pre>
              </div>
              <p class="text-[11px] text-gray-500 dark:text-dark-400">
                示例不会发起真实请求；请替换为控制台创建的密钥与可用模型，模型权限以账户分组配置为准。
              </p>
            </div>
          </div>

          <!-- 3 Key Numbers -->
          <div class="mt-8 grid gap-3 border-t border-gray-200/60 pt-6 dark:border-dark-700/60 sm:grid-cols-3">
            <div class="showcase-sub rounded-xl px-4 py-3 text-center">
              <div class="text-2xl font-bold tabular-nums text-gray-900 dark:text-white">5+ 家族</div>
              <div class="text-xs text-gray-500 dark:text-dark-400">主流大模型原生协议覆盖</div>
            </div>
            <div class="showcase-sub rounded-xl px-4 py-3 text-center">
              <div class="text-2xl font-bold tabular-nums text-gray-900 dark:text-white">透明倍率</div>
              <div class="text-xs text-gray-500 dark:text-dark-400">按分组与真实 Token 精确核算</div>
            </div>
            <div class="showcase-sub rounded-xl px-4 py-3 text-center">
              <div class="text-2xl font-bold tabular-nums text-gray-900 dark:text-white">3 分钟</div>
              <div class="text-xs text-gray-500 dark:text-dark-400">替换 Base URL 即可完成迁移</div>
            </div>
          </div>
        </section>

        <!-- Filterable Model Showcase Table -->
        <section id="showcase-models" class="card overflow-hidden p-6 sm:p-8 space-y-5">
          <div class="flex flex-wrap items-end justify-between gap-4">
            <div>
              <p class="text-xs font-semibold uppercase tracking-widest text-primary-600 dark:text-primary-400">模型目录</p>
              <h2 class="mt-1 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">按家族筛选，常用模型一目了然。</h2>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">实际可用模型、分组倍率与实时价格以控制台模型广场与账单为准。</p>
            </div>
            <router-link to="/model-plaza" class="btn btn-secondary btn-sm">进入完整模型广场 →</router-link>
          </div>

          <div class="flex flex-wrap gap-2">
            <button
              v-for="cat in categories"
              :key="cat"
              type="button"
              class="btn btn-sm"
              :class="activeCategory === cat ? 'btn-primary' : 'btn-secondary'"
              @click="activeCategory = cat"
            >
              {{ cat }}
            </button>
          </div>

          <div class="overflow-x-auto rounded-xl border border-gray-200/60 dark:border-dark-700/60">
            <table class="w-full text-left text-sm">
              <thead>
                <tr>
                  <th class="px-4 py-3">模型</th>
                  <th class="px-4 py-3">厂商</th>
                  <th class="px-4 py-3">协议</th>
                  <th class="px-4 py-3 text-right">适用场景</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-200/60 dark:divide-dark-700/60">
                <tr v-for="row in filteredModels" :key="row.name">
                  <td class="px-4 py-3 font-mono text-xs font-semibold text-gray-900 dark:text-white sm:text-sm">{{ row.name }}</td>
                  <td class="px-4 py-3"><span class="badge badge-gray">{{ row.vendor }}</span></td>
                  <td class="px-4 py-3 font-mono text-xs text-gray-600 dark:text-dark-300">{{ row.protocol }}</td>
                  <td class="px-4 py-3 text-right text-xs text-gray-600 dark:text-dark-300">{{ row.scene }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- Capabilities -->
        <section id="showcase-features" class="space-y-5">
          <div>
            <p class="text-xs font-semibold uppercase tracking-widest text-primary-600 dark:text-primary-400">能力</p>
            <h2 class="mt-1 text-2xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-3xl">少折腾，多产出。</h2>
          </div>
          <div class="grid gap-5 md:grid-cols-3">
            <article class="card p-6">
              <span class="badge badge-primary mb-3">零改动</span>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">协议兼容</h3>
              <p class="mt-2 text-sm text-gray-600 dark:text-dark-400">兼容 OpenAI 与 Anthropic 接口，Codex、Claude Code、Cursor 只需替换 Base URL 与 Key。</p>
            </article>
            <article class="card p-6">
              <span class="badge badge-success mb-3">自动容灾</span>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">多路上游</h3>
              <p class="mt-2 text-sm text-gray-600 dark:text-dark-400">同一把密钥在多条上游间自动分配，单条通道异常时无缝切换不中断。</p>
            </article>
            <article class="card p-6">
              <span class="badge badge-gray mb-3">实时账单</span>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">用量可查</h3>
              <p class="mt-2 text-sm text-gray-600 dark:text-dark-400">请求、Token、费用与余额逐笔留痕，按项目拆分密钥与独立额度。</p>
            </article>
          </div>
        </section>

        <!-- 3-Step CTA -->
        <section id="showcase-steps" class="card p-6 sm:p-10">
          <div class="mb-6 text-center">
            <h2 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-3xl">三步，开始调用。</h2>
          </div>
          <div class="grid gap-4 md:grid-cols-3">
            <div class="showcase-sub rounded-xl p-5">
              <span class="badge badge-primary mb-2 font-mono">1</span>
              <h3 class="font-semibold text-gray-900 dark:text-white">创建密钥</h3>
              <p class="mt-1 text-xs text-gray-600 dark:text-dark-400">登录控制台，为项目生成一把独立 Key。</p>
            </div>
            <div class="showcase-sub rounded-xl p-5">
              <span class="badge badge-primary mb-2 font-mono">2</span>
              <h3 class="font-semibold text-gray-900 dark:text-white">替换地址</h3>
              <p class="mt-1 text-xs text-gray-600 dark:text-dark-400">把客户端 Base URL 指向本站网关地址。</p>
            </div>
            <div class="showcase-sub rounded-xl p-5">
              <span class="badge badge-primary mb-2 font-mono">3</span>
              <h3 class="font-semibold text-gray-900 dark:text-white">开始调用</h3>
              <p class="mt-1 text-xs text-gray-600 dark:text-dark-400">选好模型直接请求，用量与费用实时可见。</p>
            </div>
          </div>
          <div class="mt-8 text-center">
            <router-link :to="consolePath" class="btn btn-primary px-8 py-3">
              现在开始，几秒接入
              <Icon name="arrowRight" size="sm" :stroke-width="2" />
            </router-link>
          </div>
        </section>
      </div>
    </main>

    <BrandHomeFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAuthStore } from '@/stores'
import BrandHomeHeader from './components/BrandHomeHeader.vue'
import BrandHomeFooter from './components/BrandHomeFooter.vue'
import Icon from '@/components/icons/Icon.vue'

const authStore = useAuthStore()
const consolePath = computed(() => (!authStore.isAuthenticated ? '/login' : authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const origin = computed(() => (typeof window === 'undefined' ? 'https://api.daigua.icu' : window.location.origin))

const configTabs = [
  { id: 'codex', label: 'Codex' },
  { id: 'claude', label: 'Claude Code' },
  { id: 'python', label: 'Python' },
] as const
const activeConfig = ref<(typeof configTabs)[number]['id']>('codex')
const copied = ref(false)

const configSnippet = computed(() => {
  const base = origin.value
  if (activeConfig.value === 'codex') {
    return `model_provider = "gateway"\nmodel = "YOUR_MODEL_ID"\n\n[model_providers.gateway]\nname = "AI Gateway"\nbase_url = "${base}/v1"\nwire_api = "responses"\nenv_key = "SUB2API_KEY"`
  }
  if (activeConfig.value === 'claude') {
    return `export ANTHROPIC_BASE_URL="${base}"\nexport ANTHROPIC_AUTH_TOKEN="sk-your-key"\nclaude`
  }
  return `from openai import OpenAI\nclient = OpenAI(base_url="${base}/v1", api_key="sk-your-key")\nresp = client.chat.completions.create(model="gpt-4o", messages=[{"role": "user", "content": "Hi"}])`
})

const categories = ['全部', 'Claude', 'GPT', 'Gemini', 'Grok', 'DeepSeek'] as const
const activeCategory = ref<(typeof categories)[number]>('全部')

const showcaseModels = [
  { name: 'claude-sonnet-4', vendor: 'Claude', protocol: '/v1/messages', scene: '代码工程 · 长上下文推理' },
  { name: 'claude-opus-4', vendor: 'Claude', protocol: '/v1/messages', scene: '复杂架构与深度分析' },
  { name: 'gpt-5', vendor: 'GPT', protocol: '/v1/responses', scene: '通用推理 · 工具调用' },
  { name: 'gpt-4o', vendor: 'GPT', protocol: '/v1/chat/completions', scene: '高速多模态对话' },
  { name: 'gemini-2.5-pro', vendor: 'Gemini', protocol: '/v1beta/models', scene: '百万上下文 · 多模态理解' },
  { name: 'grok-3', vendor: 'Grok', protocol: '/v1/chat/completions', scene: '实时推理与代码辅助' },
  { name: 'deepseek-r1', vendor: 'DeepSeek', protocol: '/v1/chat/completions', scene: '高性价比深度推理' },
]

const filteredModels = computed(() => (
  activeCategory.value === '全部'
    ? showcaseModels
    : showcaseModels.filter((m) => m.vendor === activeCategory.value)
))

async function copyConfig() {
  try {
    await navigator.clipboard?.writeText(configSnippet.value)
    copied.value = true
    setTimeout(() => { copied.value = false }, 1800)
  } catch {
    copied.value = false
  }
}
</script>

<style scoped>
.showcase-sub {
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
