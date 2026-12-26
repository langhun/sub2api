<template>
  <div class="shour-home">
    <!-- Minimal Transparent Editorial Top Bar -->
    <header class="sh-header">
      <nav class="sh-nav" :aria-label="bi('主导航', 'Primary navigation')">
        <router-link to="/" class="sh-brand">
          <SiteLogo :src="siteLogo" class="sh-brand-logo" />
          <span>{{ siteName }}</span>
        </router-link>

        <div class="sh-links">
          <a :href="docUrl" target="_blank" rel="noopener noreferrer">{{ bi('新手教程', 'Quick Guide') }}</a>
          <router-link to="/model-plaza">{{ bi('模型广场', 'Model Plaza') }}</router-link>
          <router-link to="/key-usage">{{ bi('用量查询', 'Usage Lookup') }}</router-link>
        </div>

        <div class="sh-actions">
          <LocaleSwitcher />
          <ThemeSwitcher />
          <router-link :to="consolePath" class="sh-pill-btn">
            {{ isAuthenticated ? bi('控制台', 'Console') : bi('登录', 'Sign In') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="sh-main">
      <!-- FIG. 01: Full-Bleed Editorial Poster Hero -->
      <section class="sh-hero">
        <div class="sh-ribbon-grid" aria-hidden="true">
          <div class="sh-ribbon-col">
            <span class="sh-ribbon-label">// ENDPOINTS</span>
            <span v-for="ep in endpoints" :key="ep" class="sh-ribbon-item">{{ ep }}</span>
          </div>
          <div class="sh-ribbon-col sh-ribbon-col-right">
            <span class="sh-ribbon-label">// CLIENTS</span>
            <span v-for="cl in ['CLAUDE CODE', 'CODEX CLI', 'GEMINI CLI', 'OPENCODE']" :key="cl" class="sh-ribbon-item">{{ cl }}</span>
            <span class="sh-ribbon-fig">FIG. 01 / RIBBON</span>
          </div>
        </div>

        <div class="sh-hero-center">
          <span class="sh-mark">
            <SiteLogo :src="siteLogo" class="sh-mark-img" />
          </span>
          <p class="sh-kicker">MULTI-MODEL GATEWAY</p>
          <h1 class="sh-wordmark">
            <span>{{ wordmarkParts[0] }}</span>
            <em v-if="wordmarkParts[1]">{{ wordmarkParts[1] }}</em>
            <span v-if="wordmarkParts[2]">{{ wordmarkParts[2] }}</span>
          </h1>
          <p class="sh-lead">{{ siteSubtitle }}</p>

          <div class="sh-hero-actions">
            <router-link :to="consolePath" class="sh-btn-primary">
              {{ bi('获取 API Key', 'Get API Key') }} <span aria-hidden="true">↗</span>
            </router-link>
            <router-link v-if="!isAuthenticated" to="/login" class="sh-btn-ghost">{{ bi('登录', 'Sign In') }}</router-link>
            <a href="#sh-arch" class="sh-btn-ghost">{{ bi('了解更多', 'Learn More') }}</a>
          </div>

          <a href="#sh-arch" class="sh-scroll-cue" :aria-label="bi('向下浏览', 'Scroll down')">
            <span></span>
          </a>
        </div>
      </section>

      <!-- FIG. 02: Asymmetric Editorial Architecture + Terminal Config -->
      <section id="sh-arch" class="sh-section">
        <div class="sh-shell">
          <div class="sh-fig-line">
            <span>{{ bi('FIG. 02  /  快速接入与架构', 'FIG. 02  /  INTEGRATION & ARCHITECTURE') }}</span>
            <div class="sh-fig-links">
              <a :href="docUrl" target="_blank" rel="noopener noreferrer">{{ bi('新手教程 →', 'Docs →') }}</a>
              <router-link to="/model-plaza">{{ bi('浏览模型广场 →', 'Model Plaza →') }}</router-link>
              <router-link to="/key-usage">{{ bi('查询 Key 用量 →', 'Key Usage →') }}</router-link>
            </div>
          </div>

          <h2 class="sh-h2">{{ bi('一套密钥，接入你常用的全部客户端。', 'One key for every client in your daily stack.') }}</h2>
          <p class="sh-sub">
            {{
              bi(
                '无需反复配置多个订阅账号与代理，替换 Base URL 与 API Key 即可直接切换主流模型。',
                'Skip juggling multiple subscriptions and proxies. Swap in your Base URL and API key to reach every flagship model directly.',
              )
            }}
          </p>

          <div class="sh-split">
            <div class="sh-pillars">
              <article v-for="p in pillars" :key="p.num" class="sh-pillar">
                <span class="sh-num">{{ p.num }}</span>
                <div>
                  <h3>{{ p.title }}</h3>
                  <p>{{ p.desc }}</p>
                </div>
              </article>
            </div>

            <div class="sh-terminal-card">
              <div class="sh-tab-bar">
                <div class="sh-tabs" role="tablist">
                  <button
                    v-for="tab in clientTabs"
                    :key="tab.id"
                    type="button"
                    role="tab"
                    :aria-selected="activeClient === tab.id"
                    :class="['sh-tab', activeClient === tab.id && 'is-active']"
                    @click="activeClient = tab.id"
                  >
                    {{ tab.label }}
                  </button>
                </div>
                <button type="button" class="sh-copy-btn" @click="copySnippet">
                  {{ copied ? bi('已复制', 'Copied') : bi('复制配置', 'Copy Config') }}
                </button>
              </div>
              <pre class="sh-code" data-terminal-code>{{ currentSnippet }}</pre>
              <div class="sh-endpoint-bar">
                <span class="sh-ep-caption">{{ bi('支持原生协议直通', 'Native protocol pass-through') }}</span>
                <div class="sh-ep-list">
                  <code v-for="ep in endpoints.slice(0, 4)" :key="ep">{{ ep }}</code>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- FIG. 03: Large Editorial Closing Statement -->
      <section class="sh-section sh-closing">
        <div class="sh-shell sh-closing-inner">
          <span class="sh-fig-tag">FIG. 03 &nbsp;/&nbsp; GLYPH</span>
          <h2 class="sh-closing-title">{{ bi('从一个密钥开始。', 'Start with a single key.') }}</h2>
          <p class="sh-closing-desc">{{ bi('注册即可创建密钥，按量付费，随时停用。', 'Create a key in seconds, pay strictly by usage, and revoke anytime.') }}</p>
          <div class="sh-hero-actions">
            <router-link :to="consolePath" class="sh-btn-primary">{{ bi('获取 API Key ↗', 'Get API Key ↗') }}</router-link>
            <router-link to="/model-plaza" class="sh-btn-ghost">{{ bi('模型广场 →', 'Model Plaza →') }}</router-link>
          </div>
        </div>
      </section>
    </main>

    <footer class="sh-footer">
      <div class="sh-shell sh-footer-row">
        <span>&copy; {{ currentYear }} {{ siteName }}</span>
        <div class="sh-footer-links">
          <a :href="docUrl" target="_blank" rel="noopener noreferrer">{{ bi('新手教程', 'Guide') }}</a>
          <router-link to="/model-plaza">{{ bi('模型广场', 'Model Plaza') }}</router-link>
          <router-link to="/key-usage">{{ bi('Key 用量查询', 'Key Usage') }}</router-link>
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
import { useBrandHomeLocale } from './useBrandHomeLocale'

const { bi } = useBrandHomeLocale()
const appStore = useAppStore()
const authStore = useAuthStore()
const siteName = computed(() => resolveSiteName(appStore.cachedPublicSettings?.site_name || appStore.siteName))
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || bi('多模型原生协议 AI API 网关平台', 'Subscription to API Conversion Platform'))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || '/docs'))
const isAuthenticated = computed(() => authStore.isAuthenticated)
const consolePath = computed(() => (!authStore.isAuthenticated ? '/login' : authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const currentYear = getCopyrightYear()
const origin = computed(() => (typeof window === 'undefined' ? 'https://api.daigua.icu' : window.location.origin))

const wordmarkParts = computed(() => {
  const parts = siteName.value.trim().split(/\s+/)
  if (parts.length >= 3) return [parts[0] + ' ', parts[1] + ' ', parts.slice(2).join(' ')]
  if (parts.length === 2) return [parts[0] + ' ', parts[1], '']
  return [siteName.value, '', '']
})

const endpoints = ['/v1/messages', '/v1/responses', '/v1/chat/completions', '/v1beta/models', '/v1/images/generations']
const pillars = computed(() => [
  {
    num: '01',
    title: bi('多协议原样转发', 'Native Protocol Pass-Through'),
    desc: bi(
      '原生兼容 Messages、Responses、Chat Completions 与 Gemini 协议，零转译损耗。',
      'Direct compatibility with Messages, Responses, Chat Completions, and Gemini endpoints with zero translation loss.',
    ),
  },
  {
    num: '02',
    title: bi('多号池智能调度', 'Multi-Pool Smart Scheduling'),
    desc: bi(
      '自动负载均衡与异常切换，单账号限流不中断长会话与批量任务。',
      'Automatic load balancing and failover keep long-running sessions resilient against upstream rate limits.',
    ),
  },
  {
    num: '03',
    title: bi('实时透明计量', 'Real-Time Transparent Metering'),
    desc: bi(
      '按实际 Token 与缓存命中精确核算，支持独立 Key 用量查询与配额上限。',
      'Exact token and cache-hit accounting per request, paired with standalone key usage lookup and quota caps.',
    ),
  },
])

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
  if (activeClient.value === 'claude') return `export ANTHROPIC_BASE_URL="${base}"\nexport ANTHROPIC_AUTH_TOKEN="sk-your-api-key"\nclaude`
  if (activeClient.value === 'codex') return `export OPENAI_BASE_URL="${base}/v1"\nexport OPENAI_API_KEY="sk-your-api-key"\ncodex`
  if (activeClient.value === 'gemini') return `export GEMINI_API_BASE="${base}"\nexport GEMINI_API_KEY="sk-your-api-key"\ngemini`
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
/* Inspired by api-image.shour.bond/home × Apple Editorial Precision:
   Sage-stone light canvas & obsidian-forest dark canvas, Bodoni/Georgia monumental
   wordmark, mono technical ribbon, hairline architecture dividers, glass controls. */
.shour-home {
  --sh-bg: rgb(244 246 242 / 55%);
  --sh-surface: rgb(255 255 255 / 68%);
  --sh-ink: #18201b;
  --sh-muted: #4b5a52;
  --sh-line: rgb(24 32 27 / 12%);
  --sh-accent: #0b6e58;
  --sh-accent-soft: rgb(11 110 88 / 11%);
  --sh-btn-bg: #1b221e;
  --sh-btn-fg: #f4f6f2;
  position: relative;
  z-index: 1;
  min-height: 100vh;
  background:
    radial-gradient(900px 460px at 50% 0%, rgb(181 237 200 / 22%), transparent 68%),
    var(--sh-bg);
  color: var(--sh-ink);
  font-family: -apple-system, BlinkMacSystemFont, "SF Pro Text", "PingFang SC", sans-serif;
  -webkit-font-smoothing: antialiased;
}

:global(.dark) .shour-home {
  --sh-bg: rgb(13 16 14 / 58%);
  --sh-surface: rgb(24 30 28 / 72%);
  --sh-ink: #eaf0e8;
  --sh-muted: #98a59b;
  --sh-line: rgb(234 240 232 / 12%);
  --sh-accent: #b5edc8;
  --sh-accent-soft: rgb(181 237 200 / 12%);
  --sh-btn-bg: #eef1ea;
  --sh-btn-fg: #141814;
  background:
    radial-gradient(900px 460px at 50% 0%, rgb(181 237 200 / 12%), transparent 68%),
    var(--sh-bg);
}

.sh-header {
  position: fixed;
  top: 0;
  right: 0;
  left: 0;
  z-index: 30;
  padding: 12px 24px;
  backdrop-filter: blur(20px) saturate(150%);
  -webkit-backdrop-filter: blur(20px) saturate(150%);
  background: color-mix(in srgb, var(--sh-bg) 72%, transparent);
  border-bottom: 1px solid var(--sh-line);
}

.sh-nav {
  max-width: 1240px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.sh-brand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-family: "New York", Georgia, "Times New Roman", serif;
  font-size: 17px;
  font-weight: 600;
}
.sh-brand-logo { width: 28px; height: 28px; border-radius: 8px; object-fit: contain; }

.sh-links {
  display: flex;
  gap: 24px;
  font-size: 13px;
  color: var(--sh-muted);
}
.sh-links a:hover { color: var(--sh-ink); }

.sh-actions { display: flex; align-items: center; gap: 10px; }

.sh-pill-btn {
  padding: 7px 16px;
  border-radius: 999px;
  background: var(--sh-btn-bg);
  color: var(--sh-btn-fg);
  font-size: 13px;
  font-weight: 600;
  transition: opacity 160ms ease, transform 160ms ease;
}
.sh-pill-btn:hover { opacity: 0.9; transform: translateY(-1px); }

/* Hero Poster */
.sh-hero {
  position: relative;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 104px 24px 56px;
  border-bottom: 1px solid var(--sh-line);
}

.sh-ribbon-grid {
  position: absolute;
  inset: 96px 32px 48px;
  max-width: 1280px;
  margin: 0 auto;
  display: flex;
  justify-content: space-between;
  pointer-events: none;
}

.sh-ribbon-col {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 11px;
  color: var(--sh-muted);
}
.sh-ribbon-col-right { text-align: right; }
.sh-ribbon-label { color: var(--sh-accent); font-weight: 700; margin-bottom: 4px; }
.sh-ribbon-item { opacity: 0.72; }
.sh-ribbon-fig { margin-top: auto; letter-spacing: 0.14em; opacity: 0.55; }

.sh-hero-center {
  position: relative;
  z-index: 2;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  max-width: 920px;
}

.sh-mark {
  display: grid;
  width: 68px;
  height: 68px;
  place-items: center;
  border-radius: 50%;
  border: 1px solid var(--sh-line);
  background: var(--sh-surface);
  box-shadow: 0 12px 32px rgb(0 0 0 / 7%);
  margin-bottom: 22px;
}
.sh-mark-img { width: 38px; height: 38px; object-fit: contain; }

.sh-kicker {
  margin: 0 0 14px;
  font-family: ui-monospace, monospace;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.24em;
  color: var(--sh-accent);
}

.sh-wordmark {
  margin: 0;
  font-family: "New York", "Didot", "Bodoni MT", Georgia, "Songti SC", serif;
  font-size: clamp(3.4rem, 9.2vw, 7.8rem);
  font-weight: 500;
  line-height: 0.96;
  letter-spacing: -0.025em;
}
.sh-wordmark em {
  font-style: italic;
  color: var(--sh-accent);
}

.sh-lead {
  margin: 22px 0 32px;
  max-width: 520px;
  font-size: 16px;
  color: var(--sh-muted);
}

.sh-hero-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 12px;
}

.sh-btn-primary {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 46px;
  padding: 0 24px;
  border-radius: 12px;
  background: var(--sh-btn-bg);
  color: var(--sh-btn-fg);
  font-size: 14px;
  font-weight: 600;
  transition: transform 180ms ease, opacity 180ms ease;
}
.sh-btn-primary:hover { transform: translateY(-1px); opacity: 0.92; }

.sh-btn-ghost {
  display: inline-flex;
  align-items: center;
  height: 46px;
  padding: 0 22px;
  border-radius: 12px;
  border: 1px solid var(--sh-line);
  background: var(--sh-surface);
  backdrop-filter: blur(12px);
  color: var(--sh-ink);
  font-size: 14px;
  font-weight: 500;
  transition: background-color 180ms ease;
}
.sh-btn-ghost:hover { background: var(--sh-accent-soft); }

.sh-scroll-cue {
  margin-top: 48px;
  display: flex;
  justify-content: center;
}
.sh-scroll-cue span {
  width: 1px;
  height: 42px;
  background: linear-gradient(to bottom, var(--sh-accent), transparent);
}

/* Sections */
.sh-shell {
  max-width: 1180px;
  margin: 0 auto;
  padding: 0 24px;
}
.sh-section {
  padding: 88px 0;
  border-bottom: 1px solid var(--sh-line);
}

.sh-fig-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 24px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--sh-line);
  font-family: ui-monospace, monospace;
  font-size: 11px;
  letter-spacing: 0.12em;
  color: var(--sh-muted);
}
.sh-fig-links { display: flex; flex-wrap: wrap; gap: 18px; }
.sh-fig-links a { color: var(--sh-accent); font-weight: 600; }
.sh-fig-links a:hover { text-decoration: underline; }

.sh-h2 {
  margin: 0;
  font-family: "New York", Georgia, "PingFang SC", serif;
  font-size: clamp(2rem, 4vw, 3rem);
  font-weight: 600;
  letter-spacing: -0.025em;
}
.sh-sub {
  margin: 12px 0 40px;
  max-width: 620px;
  color: var(--sh-muted);
  font-size: 15px;
}

.sh-split {
  display: grid;
  grid-template-columns: minmax(0, 0.92fr) minmax(0, 1.08fr);
  gap: 32px;
  align-items: start;
}

.sh-pillars {
  display: flex;
  flex-direction: column;
  border-top: 1px solid var(--sh-line);
}
.sh-pillar {
  display: grid;
  grid-template-columns: 44px minmax(0, 1fr);
  gap: 14px;
  padding: 22px 0;
  border-bottom: 1px solid var(--sh-line);
}
.sh-num {
  font-family: ui-monospace, monospace;
  font-size: 13px;
  font-weight: 700;
  color: var(--sh-accent);
  padding-top: 3px;
}
.sh-pillar h3 { margin: 0 0 6px; font-size: 17px; font-weight: 600; }
.sh-pillar p { margin: 0; font-size: 14px; color: var(--sh-muted); line-height: 1.65; }

.sh-terminal-card {
  overflow: hidden;
  border-radius: 18px;
  border: 1px solid var(--sh-line);
  background: var(--sh-surface);
  box-shadow: 0 20px 48px rgb(0 0 0 / 8%);
  backdrop-filter: blur(20px);
}
.sh-tab-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--sh-line);
}
.sh-tabs { display: flex; flex-wrap: wrap; gap: 6px; }
.sh-tab {
  padding: 6px 12px;
  border-radius: 8px;
  border: 0;
  background: transparent;
  color: var(--sh-muted);
  font-family: ui-monospace, monospace;
  font-size: 12px;
  cursor: pointer;
}
.sh-tab.is-active {
  background: var(--sh-accent-soft);
  color: var(--sh-accent);
  font-weight: 700;
}
.sh-copy-btn {
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid var(--sh-line);
  background: transparent;
  color: var(--sh-ink);
  font-size: 12px;
  cursor: pointer;
}
.sh-copy-btn:hover { background: var(--sh-accent-soft); }

.sh-code {
  margin: 0;
  padding: 22px 20px;
  overflow-x: auto;
  background: #141916 !important;
  color: #eaf0e8 !important;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 13px;
  line-height: 1.8;
  border-radius: 0 !important;
  box-shadow: none !important;
}

.sh-endpoint-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid var(--sh-line);
  font-size: 12px;
}
.sh-ep-caption { color: var(--sh-muted); }
.sh-ep-list { display: flex; flex-wrap: wrap; gap: 6px; }
.sh-ep-list code {
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--sh-accent-soft) !important;
  color: var(--sh-accent) !important;
  font-size: 11px;
}

/* Closing */
.sh-closing { text-align: center; }
.sh-closing-inner { display: flex; flex-direction: column; align-items: center; }
.sh-fig-tag {
  font-family: ui-monospace, monospace;
  font-size: 11px;
  letter-spacing: 0.18em;
  color: var(--sh-accent);
  margin-bottom: 14px;
}
.sh-closing-title {
  margin: 0;
  font-family: "New York", Georgia, "PingFang SC", serif;
  font-size: clamp(2.4rem, 5.5vw, 4.4rem);
  font-weight: 500;
  letter-spacing: -0.025em;
}
.sh-closing-desc { margin: 14px 0 30px; color: var(--sh-muted); font-size: 15px; }

.sh-footer { padding: 28px 0; font-size: 13px; color: var(--sh-muted); }
.sh-footer-row { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 12px; }
.sh-footer-links { display: flex; gap: 20px; }
.sh-footer-links a:hover { color: var(--sh-ink); }

@media (max-width: 960px) {
  .sh-links,
  .sh-ribbon-grid { display: none; }
  .sh-split { grid-template-columns: 1fr; }
}
</style>
