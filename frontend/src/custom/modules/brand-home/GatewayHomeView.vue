<template>
  <div class="gateway-home">
    <!-- Crisp Top Navigation -->
    <header class="gw-header">
      <nav class="gw-shell gw-nav" :aria-label="bi('主导航', 'Primary navigation')">
        <router-link to="/" class="gw-brand">
          <SiteLogo :src="siteLogo" class="gw-logo" />
          <div class="gw-brand-text">
            <strong>{{ siteName }}</strong>
            <span>API GATEWAY</span>
          </div>
        </router-link>

        <div class="gw-nav-actions">
          <a href="#gw-quick" class="gw-nav-link">{{ bi('快速接入', 'Quick Start') }}</a>
          <LocaleSwitcher />
          <ThemeSwitcher />
          <router-link :to="consolePath" class="gw-btn-primary gw-btn-sm">
            {{ isAuthenticated ? bi('控制台', 'Console') : bi('登录', 'Sign In') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="gw-shell">
      <!-- Asymmetric Hero + Floating Live Console Scene -->
      <section class="gw-hero">
        <div class="gw-hero-copy">
          <span class="gw-eyebrow">{{ bi('统一的 AI 模型接入平台', 'Unified AI Model Gateway') }}</span>
          <h1 class="gw-h1">
            <template v-if="isZh">让每一个想法，<br />都有实现的可能</template>
            <template v-else>Turn every idea<br /> into reality.</template>
          </h1>
          <p class="gw-sub">{{ siteSubtitle }}</p>

          <div class="gw-cta-row">
            <router-link :to="consolePath" class="gw-btn-primary">{{ bi('立即开始', 'Get Started') }}</router-link>
            <router-link to="/key-usage" class="gw-btn-secondary">{{ bi('API Key 用量查询', 'Key Usage Lookup') }}</router-link>
          </div>

          <div class="gw-url-box">
            <div>
              <span class="gw-url-label">{{ bi('API 接入地址', 'API Base URL') }}</span>
              <code class="gw-url-val">{{ baseUrl }}</code>
            </div>
            <button type="button" class="gw-copy-btn" @click="copyUrl">
              {{ urlCopied ? bi('已复制', 'Copied') : bi('复制地址', 'Copy URL') }}
            </button>
          </div>

          <div class="gw-inline-tags">
            <span>{{ bi('智能路由', 'Smart Routing') }}</span>
            <span>{{ bi('透明计费', 'Transparent Billing') }}</span>
            <span>{{ bi('统一接入', 'Unified Access') }}</span>
          </div>
        </div>

        <!-- Live Console Scene with SVG Trend Chart & Channel Health -->
        <div class="gw-console-scene">
          <div class="gw-console-window">
            <div class="gw-console-head">
              <div>
                <span class="gw-console-kicker">{{ bi('网关状态 · 控制台', 'Gateway Status · Console') }}</span>
                <div class="gw-console-live"><i class="gw-dot"></i>{{ bi('服务正常', 'All Systems Operational') }}</div>
              </div>
              <span class="gw-live-pill">LIVE · /v1</span>
            </div>

            <div class="gw-stat-strip">
              <div class="gw-stat-item">
                <strong>4+</strong>
                <span>{{ bi('支持的主流模型', 'Model Families') }}</span>
              </div>
              <div class="gw-stat-item">
                <strong>/v1</strong>
                <span>{{ bi('统一接口', 'Unified API') }}</span>
              </div>
              <div class="gw-stat-item">
                <strong>24H</strong>
                <span>{{ bi('线路已优化', 'Optimized Routes') }}</span>
              </div>
            </div>

            <!-- SVG Usage Trend Sparkline -->
            <div class="gw-chart-box">
              <div class="gw-chart-meta">
                <span>{{ bi('近 24 小时 · API /v1', 'Last 24H · API /v1') }}</span>
                <span>Input · Output · Cache</span>
              </div>
              <svg class="gw-sparkline" viewBox="0 0 360 92" fill="none" aria-hidden="true">
                <defs>
                  <linearGradient id="gwArea" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stop-color="#0071e3" stop-opacity="0.28" />
                    <stop offset="100%" stop-color="#0071e3" stop-opacity="0" />
                  </linearGradient>
                </defs>
                <path d="M0 72 C 40 62, 65 44, 108 48 C 148 52, 174 22, 220 28 C 266 34, 300 14, 360 18 L 360 92 L 0 92 Z" fill="url(#gwArea)" />
                <path class="gw-spark-path" d="M0 72 C 40 62, 65 44, 108 48 C 148 52, 174 22, 220 28 C 266 34, 300 14, 360 18" stroke="#0071e3" stroke-width="2.5" stroke-linecap="round" />
              </svg>
            </div>

            <div class="gw-model-status-grid">
              <div v-for="m in liveModels" :key="m" class="gw-model-row">
                <strong>{{ m }}</strong>
                <span class="gw-ok-text"><i></i>{{ bi('服务正常', 'Healthy') }}</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Horizontal Provider Strip -->
      <section class="gw-provider-strip">
        <div class="gw-strip-copy">
          <strong>{{ bi('支持的主流模型', 'Supported Model Families') }}</strong>
          <span>{{ bi('可用模型由密钥所属分组决定', 'Available models follow your key group') }}</span>
        </div>
        <ul class="gw-strip-list">
          <li v-for="m in liveModels" :key="m">
            <span class="gw-strip-dot"></span>
            <span>{{ m }}</span>
          </li>
        </ul>
      </section>

      <!-- Asymmetric Bento Capabilities (7:5 + full-width bottom) -->
      <section class="gw-capabilities">
        <div class="gw-section-head">
          <span class="gw-eyebrow">{{ bi('产品能力', 'Capabilities') }}</span>
          <h2>{{ bi('把复杂的模型接入，收进一个接口', 'Bring complex model integration into one interface') }}</h2>
          <p>{{ bi('统一管理模型、密钥与用量，让每一次调用都稳定、清楚、可控。', 'Manage models, keys, and usage together so every call stays steady, visible, and controllable.') }}</p>
        </div>

        <div class="gw-bento">
          <article class="gw-bento-card gw-bento-wide">
            <span class="gw-tag">{{ bi('自适应路由', 'Adaptive Routing') }}</span>
            <h3>{{ bi('自动调度，让服务持续在线', 'Automated routing that stays online') }}</h3>
            <p>{{ bi('多账号池根据实时状态自动分流与切换，不必在多个平台之间反复处理异常。', 'Multi-account pools balance traffic and fail over automatically without manual intervention.') }}</p>
            <div class="gw-bento-visual">
              <span>API /v1</span>
              <span class="gw-arrow">→</span>
              <span>{{ bi('多账号池 · 故障切换', 'Account Pool · Failover') }}</span>
              <span class="gw-arrow">→</span>
              <span class="gw-ok-badge">200 OK</span>
            </div>
          </article>

          <article class="gw-bento-card">
            <span class="gw-tag">{{ bi('用量明细', 'Usage Breakdown') }}</span>
            <h3>{{ bi('用量和费用，始终清楚', 'Usage and spend, always clear') }}</h3>
            <p>{{ bi('按模型、密钥与时间查看调用趋势和成本，个人开发或团队协作都能轻松核对。', 'Inspect trends and costs by model, key, and period for both solo builders and teams.') }}</p>
            <div class="gw-mini-bars" aria-hidden="true">
              <i style="height: 45%"></i>
              <i style="height: 68%"></i>
              <i style="height: 54%"></i>
              <i style="height: 86%"></i>
              <i style="height: 74%"></i>
              <i style="height: 95%"></i>
            </div>
          </article>

          <article class="gw-bento-card gw-bento-full">
            <div>
              <span class="gw-tag">{{ bi('标准 SDK', 'Familiar SDKs') }}</span>
              <h3>{{ bi('熟悉的 SDK，一个接入地址', 'Familiar SDKs, one endpoint') }}</h3>
              <p>{{ bi('保留现有开发方式，只需替换接口地址与密钥，就能在同一套代码里切换模型。', 'Keep your current workflow — swap the Base URL and key to switch models in the same codebase.') }}</p>
            </div>
            <pre class="gw-mini-code" data-terminal-code>from openai import OpenAI
client = OpenAI(base_url="/v1")
print(client.models.list().data)</pre>
          </article>
        </div>
      </section>

      <!-- 2-Column Quick Panel -->
      <section id="gw-quick" class="gw-quick-panel">
        <div class="gw-quick-copy">
          <span class="gw-eyebrow">{{ bi('快速接入', 'Quick Start') }}</span>
          <h2>{{ bi('三步完成首次调用', 'First request in three steps') }}</h2>
          <ol class="gw-step-list">
            <li>
              <strong>{{ bi('1. 创建 API 密钥', '1. Create an API key') }}</strong>
              <span>{{ bi('登录控制台，为应用选择分组并创建密钥。', 'Sign in, pick a group for your app, and generate a key.') }}</span>
            </li>
            <li>
              <strong>{{ bi('2. 配置服务端', '2. Configure your app') }}</strong>
              <span>{{ bi('把密钥存到环境变量 OPENAI_API_KEY，按示例设置 API 地址。', 'Store your key in OPENAI_API_KEY and point base_url to the gateway.') }}</span>
            </li>
            <li>
              <strong>{{ bi('3. 验证接入', '3. Verify & monitor') }}</strong>
              <span>{{ bi('运行示例查看可用模型，调用后在使用记录中核对用量和费用。', 'Run the snippet to list available models, then inspect live usage and costs.') }}</span>
            </li>
          </ol>
        </div>

        <div class="gw-example-panel">
          <div class="gw-example-head">
            <div class="gw-lang-tabs">
              <button type="button" :class="lang === 'python' && 'is-active'" @click="lang = 'python'">Python</button>
              <button type="button" :class="lang === 'js' && 'is-active'" @click="lang = 'js'">JavaScript</button>
            </div>
            <button type="button" class="gw-copy-btn" @click="copyCode">{{ codeCopied ? bi('已复制', 'Copied') : bi('复制代码', 'Copy Code') }}</button>
          </div>
          <pre class="gw-code" data-terminal-code>{{ codeSnippet }}</pre>
        </div>
      </section>

      <!-- Signature Blue CTA Band -->
      <section class="gw-cta-band">
        <div>
          <span class="gw-cta-kicker">{{ bi('开始使用', 'Get Started') }}</span>
          <h2>{{ bi('从第一个请求开始，把产品做出来', 'Start shipping from your very first request') }}</h2>
          <p>{{ bi('创建密钥并复制接入地址，几分钟内完成首次模型调用。', 'Create a key, copy the endpoint, and run your first model call in minutes.') }}</p>
        </div>
        <router-link :to="consolePath" class="gw-cta-btn">{{ bi('立即开始', 'Start Now') }}</router-link>
      </section>
    </main>

    <footer class="gw-footer">
      <div class="gw-shell gw-footer-row">
        <span>&copy; {{ currentYear }} {{ siteName }}</span>
        <div class="gw-footer-links">
          <router-link to="/model-plaza">{{ bi('模型广场', 'Model Plaza') }}</router-link>
          <router-link to="/key-usage">{{ bi('API Key 用量查询', 'Key Usage Lookup') }}</router-link>
          <a :href="docUrl" target="_blank" rel="noopener noreferrer">{{ bi('开发文档', 'Docs') }}</a>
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

const { isZh, bi } = useBrandHomeLocale()
const appStore = useAppStore()
const authStore = useAuthStore()
const siteName = computed(() => resolveSiteName(appStore.cachedPublicSettings?.site_name || appStore.siteName))
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || bi('多模型 AI API 转换与智能调度平台', 'Multi-model AI API gateway with smart routing and transparent billing'))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || '/docs'))
const isAuthenticated = computed(() => authStore.isAuthenticated)
const consolePath = computed(() => (!authStore.isAuthenticated ? '/login' : authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const currentYear = getCopyrightYear()
const baseUrl = computed(() => `${typeof window === 'undefined' ? 'https://api.daigua.icu' : window.location.origin}/v1`)

const liveModels = ['Claude', 'GPT', 'Gemini', 'DeepSeek']
const lang = ref<'python' | 'js'>('python')
const urlCopied = ref(false)
const codeCopied = ref(false)

const codeSnippet = computed(() => (
  lang.value === 'python'
    ? `from openai import OpenAI\n\nclient = OpenAI(\n    base_url="${baseUrl.value}",\n)\n\nprint(client.models.list().data)`
    : `import OpenAI from "openai";\n\nconst client = new OpenAI({\n  baseURL: "${baseUrl.value}",\n});\n\nconsole.log((await client.models.list()).data);`
))

async function copyUrl() {
  try {
    await navigator.clipboard?.writeText(baseUrl.value)
    urlCopied.value = true
    setTimeout(() => { urlCopied.value = false }, 1800)
  } catch { urlCopied.value = false }
}

async function copyCode() {
  try {
    await navigator.clipboard?.writeText(codeSnippet.value)
    codeCopied.value = true
    setTimeout(() => { codeCopied.value = false }, 1800)
  } catch { codeCopied.value = false }
}
</script>

<style scoped>
/* Inspired by whiteapi.dev/home × Apple Precision Blue SaaS:
   Cool sapphire-mist canvas (#f4f7fc / #0a1221), crisp frosted bar, floating
   telemetry console with SVG curve, provider strip, asymmetric 7:5 bento,
   and a signature deep-blue gradient CTA band. */
.gateway-home {
  --gw-bg: rgb(244 247 252 / 50%);
  --gw-surface: rgb(255 255 255 / 72%);
  --gw-surface-soft: rgb(255 255 255 / 54%);
  --gw-ink: #182438;
  --gw-muted: #4b5d75;
  --gw-line: rgb(24 36 56 / 11%);
  --gw-accent: #0071e3;
  --gw-accent-hover: #005bb8;
  --gw-shadow: inset 0 1px 0 rgb(255 255 255 / 60%), 0 10px 28px rgb(30 64 175 / 7%), 0 22px 52px rgb(15 23 42 / 7%);
  position: relative;
  z-index: 1;
  min-height: 100vh;
  background:
    radial-gradient(880px 440px at 85% 5%, rgb(0 113 227 / 10%), transparent 65%),
    var(--gw-bg);
  color: var(--gw-ink);
  font-family: -apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", "PingFang SC", sans-serif;
  -webkit-font-smoothing: antialiased;
}

:global(.dark) .gateway-home {
  --gw-bg: rgb(10 18 33 / 52%);
  --gw-surface: rgb(26 34 48 / 74%);
  --gw-surface-soft: rgb(32 42 58 / 58%);
  --gw-ink: #f1f5f9;
  --gw-muted: #a2b0c4;
  --gw-line: rgb(148 163 184 / 16%);
  --gw-accent: #2997ff;
  --gw-accent-hover: #4ea9ff;
  --gw-shadow: inset 0 1px 0 rgb(255 255 255 / 9%), 0 18px 46px rgb(0 0 0 / 48%);
  background:
    radial-gradient(880px 440px at 85% 5%, rgb(41 151 255 / 14%), transparent 65%),
    var(--gw-bg);
}

.gw-shell { max-width: 1240px; margin: 0 auto; padding: 0 24px; }

.gw-header {
  position: sticky;
  top: 0;
  z-index: 30;
  background: color-mix(in srgb, var(--gw-surface) 88%, transparent);
  backdrop-filter: blur(18px) saturate(150%);
  -webkit-backdrop-filter: blur(18px) saturate(150%);
  border-bottom: 1px solid var(--gw-line);
}
.gw-nav { display: flex; height: 68px; align-items: center; justify-content: space-between; gap: 16px; }
.gw-brand { display: inline-flex; align-items: center; gap: 10px; }
.gw-logo { width: 34px; height: 34px; border-radius: 10px; object-fit: contain; }
.gw-brand-text strong { display: block; font-size: 15px; line-height: 1.1; }
.gw-brand-text span { font-family: ui-monospace, monospace; font-size: 10px; letter-spacing: 0.14em; color: var(--gw-muted); }
.gw-nav-actions { display: flex; align-items: center; gap: 12px; }
.gw-nav-link { font-size: 14px; font-weight: 500; color: var(--gw-muted); }
.gw-nav-link:hover { color: var(--gw-ink); }

.gw-btn-primary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 11px 22px;
  border-radius: 12px;
  background: var(--gw-accent);
  color: #ffffff;
  font-size: 14px;
  font-weight: 600;
  box-shadow: 0 8px 20px color-mix(in srgb, var(--gw-accent) 26%, transparent);
  transition: transform 180ms ease, background-color 180ms ease;
}
.gw-btn-primary:hover { transform: translateY(-1px); background: var(--gw-accent-hover); }
.gw-btn-sm { padding: 8px 16px; }

.gw-btn-secondary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 11px 20px;
  border-radius: 12px;
  border: 1px solid var(--gw-line);
  background: var(--gw-surface);
  color: var(--gw-ink);
  font-size: 14px;
  font-weight: 600;
}
.gw-btn-secondary:hover { background: var(--gw-surface-soft); }

/* Hero */
.gw-hero {
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
  align-items: center;
  gap: 56px;
  padding: 64px 0 48px;
}
.gw-eyebrow {
  display: inline-block;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--gw-accent);
  margin-bottom: 14px;
}
.gw-h1 {
  margin: 0 0 18px;
  font-size: clamp(2.5rem, 5vw, 4.3rem);
  font-weight: 730;
  line-height: 1.07;
  letter-spacing: -0.045em;
}
.gw-sub { margin: 0 0 26px; font-size: 16px; color: var(--gw-muted); }
.gw-cta-row { display: flex; flex-wrap: wrap; gap: 12px; margin-bottom: 22px; }

.gw-url-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 14px;
  border: 1px solid var(--gw-line);
  background: var(--gw-surface);
  margin-bottom: 18px;
}
.gw-url-label { display: block; font-size: 11px; color: var(--gw-muted); }
.gw-url-val { font-family: ui-monospace, monospace; font-size: 13px; font-weight: 600; color: var(--gw-ink); background: transparent !important; }
.gw-copy-btn {
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid var(--gw-line);
  background: var(--gw-surface-soft);
  color: var(--gw-ink);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.gw-copy-btn:hover { border-color: var(--gw-accent); color: var(--gw-accent); }

.gw-inline-tags { display: flex; gap: 16px; font-size: 13px; font-weight: 600; color: var(--gw-muted); }

/* Console Scene */
.gw-console-window {
  padding: 24px;
  border-radius: 22px;
  border: 1px solid var(--gw-line);
  background: var(--gw-surface);
  box-shadow: var(--gw-shadow);
  backdrop-filter: blur(20px);
}
.gw-console-head { display: flex; align-items: center; justify-content: space-between; padding-bottom: 16px; border-bottom: 1px solid var(--gw-line); }
.gw-console-kicker { display: block; font-size: 12px; color: var(--gw-muted); }
.gw-console-live { display: flex; align-items: center; gap: 7px; font-size: 15px; font-weight: 700; margin-top: 2px; }
.gw-dot { width: 8px; height: 8px; border-radius: 50%; background: #10b981; }
.gw-live-pill { padding: 4px 10px; border-radius: 999px; background: rgb(16 185 129 / 14%); color: #059669; font-family: ui-monospace, monospace; font-size: 11px; font-weight: 700; }
:global(.dark) .gw-live-pill { color: #34d399; }

.gw-stat-strip { display: grid; grid-template-columns: repeat(3, 1fr); gap: 10px; margin: 16px 0; }
.gw-stat-item { padding: 12px; border-radius: 14px; background: var(--gw-surface-soft); border: 1px solid var(--gw-line); }
.gw-stat-item strong { display: block; font-size: 20px; font-weight: 800; }
.gw-stat-item span { font-size: 11px; color: var(--gw-muted); }

.gw-chart-box { padding: 14px; border-radius: 16px; background: var(--gw-surface-soft); border: 1px solid var(--gw-line); margin-bottom: 16px; }
.gw-chart-meta { display: flex; justify-content: space-between; font-size: 11px; color: var(--gw-muted); margin-bottom: 8px; font-family: ui-monospace, monospace; }
.gw-sparkline { width: 100%; height: 82px; display: block; }

.gw-model-status-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 10px; }
.gw-model-row { display: flex; align-items: center; justify-content: space-between; padding: 10px 14px; border-radius: 12px; background: var(--gw-surface-soft); border: 1px solid var(--gw-line); font-size: 13px; }
.gw-ok-text { display: inline-flex; align-items: center; gap: 6px; font-size: 12px; color: #059669; }
:global(.dark) .gw-ok-text { color: #34d399; }
.gw-ok-text i { width: 6px; height: 6px; border-radius: 50%; background: currentColor; }

/* Provider Strip */
.gw-provider-strip {
  display: grid;
  grid-template-columns: 230px minmax(0, 1fr);
  align-items: center;
  gap: 24px;
  padding: 18px 24px;
  border-radius: 18px;
  border: 1px solid var(--gw-line);
  background: var(--gw-surface);
  margin-bottom: 72px;
}
.gw-strip-copy strong { display: block; font-size: 14px; }
.gw-strip-copy span { font-size: 12px; color: var(--gw-muted); }
.gw-strip-list { margin: 0; padding: 0; list-style: none; display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; }
.gw-strip-list li { display: flex; align-items: center; gap: 8px; padding: 10px 14px; border-radius: 12px; background: var(--gw-surface-soft); font-size: 14px; font-weight: 600; }
.gw-strip-dot { width: 8px; height: 8px; border-radius: 50%; background: var(--gw-accent); }

/* Asymmetric Bento */
.gw-capabilities { margin-bottom: 72px; }
.gw-section-head { max-width: 720px; margin-bottom: 32px; }
.gw-section-head h2 { margin: 0 0 8px; font-size: clamp(1.8rem, 3.2vw, 2.5rem); font-weight: 750; letter-spacing: -0.03em; }
.gw-section-head p { margin: 0; color: var(--gw-muted); font-size: 15px; }

.gw-bento { display: grid; grid-template-columns: 1.35fr 1fr; gap: 18px; }
.gw-bento-card {
  padding: 28px;
  border-radius: 20px;
  border: 1px solid var(--gw-line);
  background: var(--gw-surface);
  box-shadow: var(--gw-shadow);
}
.gw-bento-full {
  grid-column: 1 / -1;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  align-items: center;
  gap: 24px;
}
.gw-tag { display: inline-block; padding: 3px 10px; border-radius: 999px; background: color-mix(in srgb, var(--gw-accent) 12%, transparent); color: var(--gw-accent); font-size: 12px; font-weight: 600; margin-bottom: 12px; }
.gw-bento-card h3 { margin: 0 0 8px; font-size: 20px; font-weight: 700; }
.gw-bento-card p { margin: 0; font-size: 14px; color: var(--gw-muted); line-height: 1.65; }

.gw-bento-visual {
  margin-top: 24px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding: 16px;
  border-radius: 14px;
  background: var(--gw-surface-soft);
  border: 1px solid var(--gw-line);
  font-family: ui-monospace, monospace;
  font-size: 12px;
}
.gw-arrow { color: var(--gw-accent); font-weight: 700; }
.gw-ok-badge { padding: 2px 8px; border-radius: 6px; background: rgb(16 185 129 / 15%); color: #059669; font-weight: 700; }
:global(.dark) .gw-ok-badge { color: #34d399; }

.gw-mini-bars {
  margin-top: 24px;
  height: 76px;
  display: flex;
  align-items: flex-end;
  gap: 10px;
  padding: 12px;
  border-radius: 14px;
  background: var(--gw-surface-soft);
  border: 1px solid var(--gw-line);
}
.gw-mini-bars i { flex: 1; border-radius: 6px; background: linear-gradient(180deg, var(--gw-accent), color-mix(in srgb, var(--gw-accent) 35%, transparent)); }

.gw-mini-code {
  margin: 0;
  padding: 18px;
  border-radius: 14px;
  background: #0f172a !important;
  color: #e2e8f0 !important;
  font-family: ui-monospace, monospace;
  font-size: 12.5px;
  line-height: 1.7;
  overflow-x: auto;
  box-shadow: none !important;
}

/* Quick Panel */
.gw-quick-panel {
  display: grid;
  grid-template-columns: minmax(0, 0.85fr) minmax(0, 1.15fr);
  gap: 36px;
  align-items: center;
  padding: 36px;
  border-radius: 22px;
  border: 1px solid var(--gw-line);
  background: var(--gw-surface);
  box-shadow: var(--gw-shadow);
  margin-bottom: 48px;
}
.gw-quick-copy h2 { margin: 0 0 18px; font-size: 26px; font-weight: 750; }
.gw-step-list { margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 14px; }
.gw-step-list li strong { display: block; font-size: 14px; }
.gw-step-list li span { font-size: 13px; color: var(--gw-muted); }

.gw-example-panel { overflow: hidden; border-radius: 16px; border: 1px solid var(--gw-line); background: #0f172a; }
.gw-example-head { display: flex; align-items: center; justify-content: space-between; padding: 10px 14px; background: rgb(255 255 255 / 5%); border-bottom: 1px solid rgb(255 255 255 / 10%); }
.gw-lang-tabs { display: flex; gap: 6px; }
.gw-lang-tabs button { padding: 5px 12px; border-radius: 8px; border: 0; background: transparent; color: #94a3b8; font-size: 12px; cursor: pointer; }
.gw-lang-tabs button.is-active { background: rgb(41 151 255 / 22%); color: #ffffff; font-weight: 600; }
.gw-code { margin: 0; padding: 20px; overflow-x: auto; background: transparent !important; color: #e2e8f0 !important; font-family: ui-monospace, monospace; font-size: 13px; line-height: 1.75; box-shadow: none !important; }

/* Signature Blue CTA Band */
.gw-cta-band {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 40px 44px;
  border-radius: 24px;
  color: #ffffff;
  background:
    radial-gradient(circle at 90% 10%, rgb(125 211 252 / 28%), transparent 280px),
    linear-gradient(125deg, #0071e3 0%, #1d4ed8 55%, #312e81 100%);
  box-shadow: 0 22px 54px rgb(0 113 227 / 24%);
  margin-bottom: 48px;
}
.gw-cta-kicker { font-size: 12px; font-weight: 700; opacity: 0.8; }
.gw-cta-band h2 { margin: 6px 0 8px; font-size: clamp(1.5rem, 3vw, 2.1rem); font-weight: 750; }
.gw-cta-band p { margin: 0; font-size: 14px; opacity: 0.85; }
.gw-cta-btn {
  padding: 12px 26px;
  border-radius: 12px;
  background: #ffffff;
  color: #182438;
  font-size: 14px;
  font-weight: 700;
}
.gw-cta-btn:hover { background: #f1f5fc; }

.gw-footer { border-top: 1px solid var(--gw-line); padding: 28px 0; font-size: 13px; color: var(--gw-muted); }
.gw-footer-row { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 12px; }
.gw-footer-links { display: flex; gap: 20px; }
.gw-footer-links a:hover { color: var(--gw-ink); }

@media (max-width: 960px) {
  .gw-hero,
  .gw-provider-strip,
  .gw-bento,
  .gw-bento-full,
  .gw-quick-panel { grid-template-columns: 1fr; }
  .gw-strip-list { grid-template-columns: repeat(2, 1fr); }
}
</style>
