<template>
  <div class="showcase-home">
    <!-- Pure Apple.com Sticky Translucent Header -->
    <header class="al-header">
      <nav class="al-nav" aria-label="主导航">
        <router-link to="/" class="al-brand">
          <SiteLogo :src="siteLogo" class="al-logo" />
          <span>{{ siteName }}</span>
        </router-link>

        <div class="al-links">
          <a href="#al-price">价格</a>
          <a href="#al-bento">能力</a>
          <a href="#al-setup">接入</a>
          <a href="#al-faq">问题</a>
        </div>

        <div class="al-actions">
          <LocaleSwitcher />
          <a :href="docUrl" target="_blank" rel="noopener noreferrer" class="al-link-item">文档</a>
          <ThemeSwitcher />
          <router-link :to="consolePath" class="al-pill-cta">
            {{ isAuthenticated ? '控制台' : '登录' }}
          </router-link>
        </div>
      </nav>
    </header>

    <main>
      <!-- Hero with Subtle Orbital Halo + Dark Code Card -->
      <section class="al-hero">
        <div class="al-orbit-backdrop" aria-hidden="true">
          <span class="al-ring al-ring-1"></span>
          <span class="al-ring al-ring-2"></span>
        </div>

        <div class="al-hero-grid">
          <div class="al-hero-inner">
            <span class="al-eyebrow">统一 AI 接入层</span>
            <h1 class="al-h1">一个 Key。<br />接住所有模型。</h1>
            <p class="al-lede">
              Claude、GPT、Gemini、Grok、DeepSeek —— 同一个地址，同一把密钥。换掉 Base URL，代码不用改。
            </p>
            <div class="al-cta-row">
              <router-link :to="consolePath" class="al-btn-primary">免费开始</router-link>
              <a href="#al-price" class="al-btn-secondary">查看模型与价格</a>
            </div>
            <p class="al-trust-note">无需复杂配置 · 余额不过期 · 兼容 OpenAI / Anthropic 协议</p>
          </div>

          <div class="al-visual">
            <div class="al-config-card">
              <div class="al-config-top">
                <div class="al-config-tabs">
                  <button
                    v-for="tab in configTabs"
                    :key="tab.id"
                    type="button"
                    :class="activeConfig === tab.id && 'is-active'"
                    @click="activeConfig = tab.id"
                  >
                    {{ tab.label }}
                  </button>
                </div>
                <button type="button" class="al-copy" @click="copyConfig">{{ copied ? '已复制' : '复制配置' }}</button>
              </div>
              <div class="al-config-path">{{ activeConfigPath }}</div>
              <pre class="al-config-code" data-terminal-code>{{ configSnippet }}</pre>
              <div class="al-config-foot">
                <span>配置示例 · Key + Base URL →</span>
                <span>模型权限以账户分组配置为准</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Centered 3-Stat Strip -->
      <section class="al-stats">
        <div class="al-stat">
          <strong>100+</strong>
          <span>主流在线模型</span>
        </div>
        <div class="al-stat">
          <strong>透明倍率</strong>
          <span>按真实用量核算</span>
        </div>
        <div class="al-stat">
          <strong>3 分钟</strong>
          <span>完成客户端接入</span>
        </div>
      </section>

      <!-- Filterable Model & Protocol Table -->
      <section id="al-price" class="al-section">
        <header class="al-head">
          <span class="al-section-kicker">模型与价格</span>
          <h2>按厂商筛选，常用模型清晰排布。</h2>
          <p>按分组倍率与实际 Token 消耗透明计费，具体价格以控制台模型广场为准。</p>
        </header>

        <div class="al-price-wrap">
          <div class="al-cat-bar">
            <button
              v-for="cat in categories"
              :key="cat"
              type="button"
              :class="['al-cat-pill', activeCategory === cat && 'is-active']"
              @click="activeCategory = cat"
            >
              {{ cat }}
            </button>
            <router-link to="/model-plaza" class="al-plaza-link">查看完整模型广场 →</router-link>
          </div>

          <div class="al-table-scroll">
            <table class="al-table">
              <thead>
                <tr>
                  <th>模型</th>
                  <th>厂商</th>
                  <th>原生协议</th>
                  <th class="al-right">典型场景</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in filteredModels" :key="row.name">
                  <td class="al-mono al-strong">{{ row.name }}</td>
                  <td><span class="al-vendor-tag">{{ row.vendor }}</span></td>
                  <td class="al-mono al-muted">{{ row.protocol }}</td>
                  <td class="al-right al-muted">{{ row.scene }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>

      <!-- Apple 2x2 Bento Grid -->
      <section id="al-bento" class="al-section">
        <header class="al-head al-head-center">
          <span class="al-section-kicker">能力</span>
          <h2>少折腾，多产出。</h2>
        </header>

        <div class="al-bento">
          <article class="al-bento-card al-bento-span2">
            <span class="al-bento-kicker">零改动</span>
            <h3>协议兼容</h3>
            <p>原生兼容 OpenAI、Anthropic 与 Gemini 接口。Codex、Claude Code、Cursor 只需替换 Base URL 与 Key 即可无缝工作。</p>
          </article>
          <article class="al-bento-card">
            <span class="al-bento-kicker">自动容灾</span>
            <h3>多路上游</h3>
            <p>同一把密钥在多条上游通道间智能分配，单通道波动自动切换，长会话不中断。</p>
          </article>
          <article class="al-bento-card">
            <span class="al-bento-kicker">实时账单</span>
            <h3>用量可查</h3>
            <p>请求、Token、缓存命中与扣费逐笔留痕，按项目拆分密钥与独立额度。</p>
          </article>
        </div>
      </section>

      <!-- 3-Step Setup + Black Code Bar -->
      <section id="al-setup" class="al-section">
        <header class="al-head al-head-center">
          <span class="al-section-kicker">接入</span>
          <h2>三步，开始调用。</h2>
        </header>

        <ol class="al-steps">
          <li>
            <span>1</span>
            <h3>创建密钥</h3>
            <p>登录控制台，为项目生成一把独立 Key。</p>
          </li>
          <li>
            <span>2</span>
            <h3>替换地址</h3>
            <p>把客户端 Base URL 指向本站网关。</p>
          </li>
          <li>
            <span>3</span>
            <h3>开始调用</h3>
            <p>选好模型直接请求，用量与费用实时可见。</p>
          </li>
        </ol>

        <div class="al-dark-code">
          <div class="al-dark-code-bar">
            <span>curl</span>
            <button type="button" @click="copyCurl">{{ curlCopied ? '已复制' : '复制' }}</button>
          </div>
          <pre data-terminal-code>{{ curlExample }}</pre>
        </div>
      </section>

      <!-- Clean Apple Accordion FAQ -->
      <section id="al-faq" class="al-section">
        <header class="al-head al-head-center">
          <h2>你可能关心的事</h2>
        </header>
        <div class="al-faq">
          <details v-for="item in faqs" :key="item.q" class="al-faq-item">
            <summary>{{ item.q }}</summary>
            <p>{{ item.a }}</p>
          </details>
        </div>
      </section>

      <!-- Apple Keynote Blue-Purple-Magenta Final CTA -->
      <section class="al-section al-final-wrap">
        <div class="al-final">
          <h2>现在开始。几秒接入。</h2>
          <p>同一把密钥，统一接入所有主流大模型。</p>
          <router-link :to="consolePath" class="al-btn-invert">
            {{ isAuthenticated ? '进入控制台' : '免费开始' }}
          </router-link>
        </div>
      </section>
    </main>

    <footer class="al-footer">
      <div class="al-footer-inner">
        <span>&copy; {{ currentYear }} {{ siteName }}</span>
        <div class="al-footer-links">
          <a :href="docUrl" target="_blank" rel="noopener noreferrer">文档</a>
          <router-link to="/model-plaza">模型广场</router-link>
          <router-link to="/key-usage">Key 用量查询</router-link>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAppStore, useAuthStore } from '@/stores'
import { getCopyrightYear, resolveSiteName } from '@/custom/branding'
import { sanitizeUrl } from '@/utils/url'
import SiteLogo from '@/custom/modules/brand-identity/SiteLogo.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeSwitcher from '@/custom/modules/apple-theme/ThemeSwitcher.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const siteName = computed(() => resolveSiteName(appStore.cachedPublicSettings?.site_name || appStore.siteName))
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || '/docs'))
const isAuthenticated = computed(() => authStore.isAuthenticated)
const consolePath = computed(() => (!authStore.isAuthenticated ? '/login' : authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const currentYear = getCopyrightYear()
const origin = computed(() => (typeof window === 'undefined' ? 'https://api.daigua.icu' : window.location.origin))

const configTabs = [
  { id: 'codex', label: 'Codex', path: '~/.codex/config.toml' },
  { id: 'claude', label: 'Claude Code', path: '~/.zshrc' },
  { id: 'python', label: 'Python', path: 'client.py' },
] as const
const activeConfig = ref<(typeof configTabs)[number]['id']>('codex')
const copied = ref(false)
const curlCopied = ref(false)

const activeConfigPath = computed(() => configTabs.find((t) => t.id === activeConfig.value)?.path ?? '')
const configSnippet = computed(() => {
  const base = origin.value
  if (activeConfig.value === 'codex') {
    return `model_provider = "gateway"\nmodel = "YOUR_MODEL_ID"\n\n[model_providers.gateway]\nname = "AI Gateway"\nbase_url = "${base}/v1"\nwire_api = "responses"\nenv_key = "SUB2API_KEY"`
  }
  if (activeConfig.value === 'claude') {
    return `export ANTHROPIC_BASE_URL="${base}"\nexport ANTHROPIC_AUTH_TOKEN="sk-your-key"\nclaude`
  }
  return `from openai import OpenAI\n\nclient = OpenAI(\n    base_url="${base}/v1",\n    api_key="sk-your-key",\n)`
})

const curlExample = computed(() => `curl ${origin.value}/v1/chat/completions \\\n  -H "Authorization: Bearer $SUB2API_KEY" \\\n  -H "Content-Type: application/json" \\\n  -d '{"model":"gpt-5","messages":[{"role":"user","content":"Hello"}]}'`)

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

const faqs = [
  { q: '需要修改原有 SDK 或客户端代码吗？', a: '不需要。本站原生兼容 OpenAI Responses / Chat Completions、Anthropic Messages 与 Gemini 协议，替换 Base URL 与 API Key 即可直接使用。' },
  { q: '支持哪些常用开发工具？', a: '原生支持 Claude Code、Codex CLI、Cursor、OpenCode、Gemini CLI 以及所有标准 Python / TypeScript SDK。' },
  { q: '用量和费用如何查看？', a: '每次请求的输入/输出 Token、缓存命中、模型与实际扣费都会在控制台的「使用记录」中实时呈现，也支持通过 Key 用量查询页单独查询。' },
]

async function copyConfig() {
  try {
    await navigator.clipboard?.writeText(configSnippet.value)
    copied.value = true
    setTimeout(() => { copied.value = false }, 1800)
  } catch { copied.value = false }
}

async function copyCurl() {
  try {
    await navigator.clipboard?.writeText(curlExample.value)
    curlCopied.value = true
    setTimeout(() => { curlCopied.value = false }, 1800)
  } catch { curlCopied.value = false }
}
</script>

<style scoped>
/* Inspired by likeai520.cc/home × Native Apple.com Keynote Design:
   #f5f5f7 / #000000 canvas, SF Pro Display tight tracking, subtle orbital rings,
   large-number centered stats, crisp white model table, 2x2 Bento, accordion FAQ,
   and iconic Apple blue-indigo-purple final CTA card. */
.showcase-home {
  --al-bg: rgb(245 245 247 / 48%);
  --al-card: rgb(255 255 255 / 72%);
  --al-card-soft: rgb(255 255 255 / 54%);
  --al-ink: #1d1d1f;
  --al-muted: #5a5a60;
  --al-line: rgb(29 29 31 / 10%);
  --al-accent: #0071e3;
  --al-shadow: inset 0 1px 0 rgb(255 255 255 / 60%), 0 12px 36px rgb(0 0 0 / 6%);
  position: relative;
  z-index: 1;
  min-height: 100vh;
  background: var(--al-bg);
  color: var(--al-ink);
  font-family: -apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", "Helvetica Neue", "PingFang SC", sans-serif;
  -webkit-font-smoothing: antialiased;
}

:global(.dark) .showcase-home {
  --al-bg: rgb(10 14 22 / 54%);
  --al-card: rgb(28 32 42 / 74%);
  --al-card-soft: rgb(36 42 54 / 62%);
  --al-ink: #f5f5f7;
  --al-muted: #a8a8b2;
  --al-line: rgb(255 255 255 / 12%);
  --al-accent: #2997ff;
  --al-shadow: inset 0 1px 0 rgb(255 255 255 / 9%), 0 18px 44px rgb(0 0 0 / 50%);
}

.al-header {
  position: sticky;
  top: 0;
  z-index: 30;
  background: color-mix(in srgb, var(--al-bg) 78%, transparent);
  backdrop-filter: saturate(180%) blur(24px);
  -webkit-backdrop-filter: saturate(180%) blur(24px);
  border-bottom: 1px solid var(--al-line);
}
.al-nav {
  max-width: 1120px;
  height: 60px;
  margin: 0 auto;
  padding: 0 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
.al-brand { display: inline-flex; align-items: center; gap: 9px; font-weight: 700; font-size: 16px; }
.al-logo { width: 28px; height: 28px; border-radius: 8px; object-fit: contain; }
.al-links { display: flex; gap: 28px; font-size: 13px; color: var(--al-muted); }
.al-links a:hover { color: var(--al-ink); }
.al-actions { display: flex; align-items: center; gap: 14px; font-size: 13px; }
.al-link-item { color: var(--al-muted); }
.al-link-item:hover { color: var(--al-ink); }
.al-pill-cta {
  padding: 6px 16px;
  border-radius: 999px;
  background: var(--al-accent);
  color: #ffffff;
  font-size: 13px;
  font-weight: 600;
}

/* Hero */
.al-hero {
  position: relative;
  overflow: hidden;
  padding: 84px 24px 68px;
}
.al-orbit-backdrop {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  pointer-events: none;
  opacity: 0.45;
}
.al-ring {
  position: absolute;
  border-radius: 50%;
  border: 1px solid color-mix(in srgb, var(--al-accent) 20%, transparent);
}
.al-ring-1 { width: 680px; height: 680px; }
.al-ring-2 { width: 1020px; height: 1020px; border-style: dashed; opacity: 0.55; }

.al-hero-grid {
  position: relative;
  z-index: 2;
  max-width: 1080px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: minmax(0, 1.02fr) minmax(0, 0.98fr);
  align-items: center;
  gap: 48px;
}
.al-eyebrow { display: inline-block; font-size: 13px; font-weight: 600; color: var(--al-accent); margin-bottom: 14px; }
.al-h1 {
  margin: 0 0 18px;
  font-size: clamp(2.6rem, 4.8vw, 3.7rem);
  font-weight: 700;
  line-height: 1.04;
  letter-spacing: -0.045em;
}
.al-lede { margin: 0 0 28px; font-size: 17px; line-height: 1.6; color: var(--al-muted); }
.al-cta-row { display: flex; flex-wrap: wrap; gap: 12px; margin-bottom: 16px; }
.al-btn-primary {
  padding: 12px 26px;
  border-radius: 999px;
  background: var(--al-accent);
  color: #ffffff;
  font-size: 15px;
  font-weight: 600;
}
.al-btn-secondary {
  padding: 12px 24px;
  border-radius: 999px;
  border: 1px solid var(--al-line);
  background: var(--al-card);
  color: var(--al-ink);
  font-size: 15px;
  font-weight: 600;
}
.al-trust-note { margin: 0; font-size: 12px; color: var(--al-muted); }

/* Config Visual Card */
.al-config-card {
  overflow: hidden;
  border-radius: 24px;
  border: 1px solid var(--al-line);
  background: var(--al-card);
  box-shadow: var(--al-shadow), 0 24px 56px rgb(0 0 0 / 8%);
}
.al-config-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid var(--al-line);
}
.al-config-tabs { display: flex; gap: 6px; }
.al-config-tabs button {
  padding: 5px 12px;
  border-radius: 999px;
  border: 0;
  background: transparent;
  color: var(--al-muted);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.al-config-tabs button.is-active { background: color-mix(in srgb, var(--al-accent) 14%, transparent); color: var(--al-accent); }
.al-copy {
  padding: 5px 12px;
  border-radius: 999px;
  border: 1px solid var(--al-line);
  background: transparent;
  color: var(--al-ink);
  font-size: 12px;
  cursor: pointer;
}
.al-config-path {
  padding: 8px 18px;
  font-family: ui-monospace, monospace;
  font-size: 11px;
  color: var(--al-muted);
  background: var(--al-card-soft);
  border-bottom: 1px solid var(--al-line);
}
.al-config-code {
  margin: 0;
  padding: 20px 18px;
  overflow-x: auto;
  background: #0b0b0d !important;
  color: #f5f5f7 !important;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 12.5px;
  line-height: 1.8;
  border-radius: 0 !important;
  box-shadow: none !important;
}
.al-config-foot {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 8px;
  padding: 11px 18px;
  font-size: 11px;
  color: var(--al-muted);
}

/* Stats */
.al-stats {
  max-width: 900px;
  margin: 12px auto 40px;
  padding: 24px;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
  text-align: center;
  border-top: 1px solid var(--al-line);
  border-bottom: 1px solid var(--al-line);
}
.al-stat strong { display: block; font-size: clamp(1.9rem, 3.2vw, 2.5rem); font-weight: 700; letter-spacing: -0.03em; }
.al-stat span { font-size: 13px; color: var(--al-muted); }

/* Sections */
.al-section { max-width: 1080px; margin: 0 auto; padding: 60px 24px; }
.al-head { max-width: 720px; margin-bottom: 32px; }
.al-head-center { margin-left: auto; margin-right: auto; text-align: center; }
.al-section-kicker { display: inline-block; font-size: 13px; font-weight: 600; color: var(--al-accent); margin-bottom: 8px; }
.al-head h2 { margin: 0 0 10px; font-size: clamp(2rem, 3.6vw, 2.8rem); font-weight: 700; letter-spacing: -0.035em; }
.al-head p { margin: 0; font-size: 15px; color: var(--al-muted); }

/* Price / Model Wrap */
.al-price-wrap {
  overflow: hidden;
  border-radius: 24px;
  border: 1px solid var(--al-line);
  background: var(--al-card);
  box-shadow: var(--al-shadow);
}
.al-cat-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding: 16px 20px;
  border-bottom: 1px solid var(--al-line);
}
.al-cat-pill {
  padding: 6px 14px;
  border-radius: 999px;
  border: 1px solid var(--al-line);
  background: transparent;
  color: var(--al-muted);
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
}
.al-cat-pill.is-active { background: var(--al-ink); color: var(--al-card); border-color: var(--al-ink); }
.al-plaza-link { margin-left: auto; font-size: 13px; font-weight: 600; color: var(--al-accent); }

.al-table-scroll { overflow-x: auto; }
.al-table { width: 100%; border-collapse: collapse; font-size: 14px; }
.al-table th {
  padding: 12px 20px;
  text-align: left;
  font-size: 12px;
  font-weight: 600;
  color: var(--al-muted);
  border-bottom: 1px solid var(--al-line);
}
.al-table td { padding: 14px 20px; border-bottom: 1px solid var(--al-line); }
.al-table tr:last-child td { border-bottom: 0; }
.al-right { text-align: right !important; }
.al-mono { font-family: ui-monospace, monospace; font-size: 13px; }
.al-strong { font-weight: 600; }
.al-muted { color: var(--al-muted); }
.al-vendor-tag { padding: 3px 9px; border-radius: 999px; background: var(--al-bg); font-size: 12px; font-weight: 600; }

/* Apple Bento */
.al-bento { display: grid; grid-template-columns: repeat(2, 1fr); gap: 18px; }
.al-bento-card {
  padding: 36px;
  border-radius: 26px;
  border: 1px solid var(--al-line);
  background: var(--al-card);
  box-shadow: var(--al-shadow);
}
.al-bento-span2 { grid-column: 1 / -1; }
.al-bento-kicker { display: inline-block; font-size: 12px; font-weight: 700; color: var(--al-accent); margin-bottom: 10px; }
.al-bento-card h3 { margin: 0 0 10px; font-size: 24px; font-weight: 700; letter-spacing: -0.02em; }
.al-bento-card p { margin: 0; max-width: 620px; font-size: 15px; line-height: 1.65; color: var(--al-muted); }

/* Setup Steps */
.al-steps {
  margin: 0 0 24px;
  padding: 0;
  list-style: none;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}
.al-steps li {
  padding: 24px;
  border-radius: 22px;
  border: 1px solid var(--al-line);
  background: var(--al-card);
}
.al-steps li span {
  display: inline-grid;
  width: 30px;
  height: 30px;
  place-items: center;
  border-radius: 50%;
  background: color-mix(in srgb, var(--al-accent) 14%, transparent);
  color: var(--al-accent);
  font-weight: 700;
  font-size: 13px;
  margin-bottom: 12px;
}
.al-steps li h3 { margin: 0 0 6px; font-size: 17px; font-weight: 700; }
.al-steps li p { margin: 0; font-size: 13px; color: var(--al-muted); }

.al-dark-code { overflow: hidden; border-radius: 20px; background: #0b0b0d; color: #f5f5f7; }
.al-dark-code-bar { display: flex; justify-content: space-between; align-items: center; padding: 10px 18px; border-bottom: 1px solid rgb(255 255 255 / 10%); font-family: ui-monospace, monospace; font-size: 12px; color: #a1a1a6; }
.al-dark-code-bar button { padding: 4px 10px; border-radius: 8px; border: 1px solid rgb(255 255 255 / 18%); background: transparent; color: #f5f5f7; font-size: 12px; cursor: pointer; }
.al-dark-code pre { margin: 0; padding: 18px; overflow-x: auto; background: transparent !important; color: inherit !important; font-family: ui-monospace, monospace; font-size: 13px; line-height: 1.75; box-shadow: none !important; }

/* FAQ */
.al-faq { max-width: 760px; margin: 0 auto; border-top: 1px solid var(--al-line); }
.al-faq-item { border-bottom: 1px solid var(--al-line); }
.al-faq-item summary {
  padding: 20px 0;
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  list-style: none;
}
.al-faq-item p { margin: 0 0 20px; font-size: 14px; line-height: 1.7; color: var(--al-muted); }

/* Final Keynote CTA */
.al-final-wrap { padding-bottom: 72px; }
.al-final {
  padding: 68px 32px;
  border-radius: 30px;
  text-align: center;
  color: #ffffff;
  background: linear-gradient(160deg, #0a84ff 0%, #5e5ce6 55%, #bf5af2 100%);
  box-shadow: 0 28px 64px rgb(94 92 230 / 28%);
}
.al-final h2 { margin: 0 0 12px; font-size: clamp(2rem, 4.6vw, 3.4rem); font-weight: 700; letter-spacing: -0.035em; }
.al-final p { margin: 0 0 28px; font-size: 16px; opacity: 0.9; }
.al-btn-invert {
  display: inline-flex;
  padding: 13px 30px;
  border-radius: 999px;
  background: #ffffff;
  color: #1d1d1f;
  font-size: 15px;
  font-weight: 700;
}
.al-btn-invert:hover { background: #f5f5f7; }

.al-footer { border-top: 1px solid var(--al-line); padding: 28px 24px; font-size: 13px; color: var(--al-muted); }
.al-footer-inner { max-width: 1080px; margin: 0 auto; display: flex; flex-wrap: wrap; justify-content: space-between; gap: 12px; }
.al-footer-links { display: flex; gap: 20px; }
.al-footer-links a:hover { color: var(--al-ink); }

@media (max-width: 900px) {
  .al-links { display: none; }
  .al-hero-grid,
  .al-stats,
  .al-bento,
  .al-steps { grid-template-columns: 1fr; }
}
</style>
