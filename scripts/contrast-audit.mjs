#!/usr/bin/env node
/**
 * contrast-audit.mjs — Apple Liquid Glass 主题 WCAG 对比度审计
 *
 * 从 frontend/src/custom/modules/apple-theme/theme.css 的当前 token 值出发,
 * 模拟"半透明玻璃表面 + 流体氛围背景"的合成色, 计算关键文本/背景组合的
 * WCAG 2.1 对比度, 输出 AA(4.5:1) / AAA(7:1) 判定报告。
 *
 * 用法:  node scripts/contrast-audit.mjs
 * 退出码: 0 = 全部通过 AA; 1 = 存在 FAIL 项 (可挂 CI / pre-commit)
 */

/* ---------------------------------------------------------------- Tokens */

const LIGHT = {
  bg: '#f4f8fd',
  text: '#1d1d1f',
  muted: '#5d5d63',
  contentMuted: '#465565',
  primary: '#0071e3',
  primaryStrong: '#0066cc',
  primaryText: '#0050ab',
  onPrimary: '#ffffff',
  danger: '#c93434',
  dangerText: '#b91c1c',
  success: '#10755d',
  warning: '#9a610f',
  fluid1: '#7aa8a4', // 环境流体色 (已降饱和)
  surface: { rgb: [255, 255, 255], alpha: 0.68 }, // --ui-surface (卡片/表格共享 68% 液态玻璃)
  tableSticky: { rgb: [255, 255, 255], alpha: 0.30 }, // --ui-table-sticky (滚动固定列柔和磨砂层)
  tableHeaderTint: { rgb: [29, 29, 31], alpha: 0.035 }, // --ui-table-header (表头轻压暗层)
  disabledOpacity: 0.9,
}

const DARK = {
  bg: '#0c121b',
  text: '#f5f5f7',
  muted: '#b8b8c0',
  primary: '#2997ff',
  primaryStrong: '#3aa1ff',
  primaryText: '#76bdff',
  onPrimary: '#0c121b',
  danger: '#ff6b63',
  success: '#63c7ad',
  warning: '#f0b35a',
  surface: { rgb: [34, 38, 47], alpha: 0.72 }, // --ui-surface (卡片/表格共享 72% 暗色玻璃)
  tableSticky: { rgb: [34, 38, 47], alpha: 0.38 }, // --ui-table-sticky (滚动固定列柔和磨砂层)
  tableHeaderTint: { rgb: [245, 245, 247], alpha: 0.045 }, // --ui-table-header (暗色表头轻提亮层)
  disabledOpacity: 0.9,
}

/* glass-breathe 动画下限 0.93 — 流体在表面上的有效强度按此衰减 */
const BREATHE_FLOOR = 0.93
/* 表面下方流体最坏混入比例 (设计估算, 见评审报告 P0-②) */
const WORST_FLUID_MIX = 0.25

/* ------------------------------------------------------------- WCAG math */

function hexToRgb(hex) {
  const value = hex.replace('#', '')
  const num = parseInt(value, 16)
  return [(num >> 16) & 255, (num >> 8) & 255, num & 255]
}

function srgbChannelToLinear(c) {
  const s = c / 255
  return s <= 0.04045 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4)
}

function relativeLuminance(rgb) {
  const [r, g, b] = rgb.map(srgbChannelToLinear)
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

function contrastRatioRgb(fgRgb, bgRgb) {
  const l1 = relativeLuminance(fgRgb)
  const l2 = relativeLuminance(bgRgb)
  const [hi, lo] = l1 >= l2 ? [l1, l2] : [l2, l1]
  return (hi + 0.05) / (lo + 0.05)
}

function contrastRatio(fgHex, bgRgb) {
  return contrastRatioRgb(hexToRgb(fgHex), bgRgb)
}

/* ------------------------------------------------- Composite backgrounds */

function mix(a, b, t) {
  return a.map((v, i) => v + (b[i] - v) * t)
}

/** 半透明表面合成在背景色之上: out = surface*alpha + bg*(1-alpha) */
function overSurface(surface, bgRgb, alpha = surface.alpha) {
  return mix(bgRgb, surface.rgb, alpha)
}

/** 页面底色混入流体色 (呼吸下限衰减后的最坏情况) */
function fluidDarkened(baseHex, fluidHex, t = WORST_FLUID_MIX * BREATHE_FLOOR) {
  return mix(hexToRgb(baseHex), hexToRgb(fluidHex), t)
}

/* ---------------------------------------------------------------- Report */

const AA = 4.5
const AAA = 7.0
const LARGE_TEXT_AA = 3.0 // >=18.66px 粗体或 >=24px 常规

const rows = []
let failed = 0

function check(label, fgHex, bgRgb, standard = AA, fgAlpha = 1) {
  const fgRgb = fgAlpha < 1 ? mix(bgRgb, hexToRgb(fgHex), fgAlpha) : hexToRgb(fgHex)
  const ratio = contrastRatioRgb(fgRgb, bgRgb)
  const pass = ratio >= standard
  const grade = ratio >= AAA ? 'AAA' : ratio >= AA ? 'AA' : ratio >= LARGE_TEXT_AA ? 'LARGE' : 'FAIL'
  if (!pass) failed += 1
  rows.push({ label, fg: fgHex, ratio, grade, pass, standard })
}

function run() {
  const L = LIGHT
  const pageBg = hexToRgb(L.bg)
  const surfaceTypical = overSurface(L.surface, pageBg)
  const surfaceWorst = overSurface(L.surface, fluidDarkened(L.bg, L.fluid1))
  const tableHeaderWorst = overSurface(L.tableHeaderTint, surfaceWorst)
  const tableStickyWorst = overSurface(L.tableSticky, surfaceWorst)

  /* 浅色模式关键组合 */
  check('正文 text / 页面底色', L.text, pageBg)
  check('正文 text / 玻璃表面 (常规)', L.text, surfaceTypical)
  check('次要 muted / 页面底色', L.muted, pageBg)
  check('次要 muted / 玻璃表面 (常规)', L.muted, surfaceTypical)
  check('次要 muted / 玻璃表面 (流体最坏)', L.muted, surfaceWorst)
  check('表头 muted 12px / 玻璃表面 (常规)', L.muted, surfaceTypical)
  check('表头 muted 12px / 玻璃表头 (流体最坏)', L.muted, tableHeaderWorst)
  check('表身正文 text / 玻璃表身 (流体最坏)', L.text, surfaceWorst)
  check('固定列正文 text / 滚动磨砂层 (最坏)', L.text, tableStickyWorst)
  check('禁用控件 muted@0.9 / 玻璃表面 (最坏)', L.muted, surfaceWorst, AA, L.disabledOpacity)
  check('内容次要 content-muted / 玻璃表面', L.contentMuted, surfaceTypical)
  check('链接 primary-text / 玻璃表面 (常规)', L.primaryText, surfaceTypical)
  check('链接 primary-text / 玻璃表面 (流体最坏)', L.primaryText, surfaceWorst)
  check('主按钮 on-primary / primary', L.onPrimary, hexToRgb(L.primary))
  check('主按钮 hover on-primary / strong', L.onPrimary, hexToRgb(L.primaryStrong))
  check('错误 danger / 玻璃表面 (常规)', L.danger, surfaceTypical)
  check('错误文本 danger-text / 玻璃表面 (常规)', L.dangerText, surfaceTypical)
  check('成功 success / 玻璃表面 (常规)', L.success, surfaceTypical)
  check('警告 warning / 玻璃表面 (常规)', L.warning, surfaceTypical)

  const D = DARK
  const darkBg = hexToRgb(D.bg)
  const darkSurface = overSurface(D.surface, darkBg)
  const darkTableHeader = overSurface(D.tableHeaderTint, darkSurface)
  const darkTableSticky = overSurface(D.tableSticky, darkSurface)
  const darkStartIndex = rows.length

  /* 暗色模式关键组合 */
  check('正文 text / 页面底色', D.text, darkBg)
  check('正文 text / 玻璃表面', D.text, darkSurface)
  check('次要 muted / 玻璃表面', D.muted, darkSurface)
  check('表头 muted 12px / 玻璃表头 (暗色)', D.muted, darkTableHeader)
  check('表身正文 text / 玻璃表身 (暗色)', D.text, darkSurface)
  check('固定列正文 text / 滚动磨砂层 (暗色)', D.text, darkTableSticky)
  check('禁用控件 muted@0.9 / 玻璃表面', D.muted, darkSurface, AA, D.disabledOpacity)
  check('链接 primary-text / 玻璃表面', D.primaryText, darkSurface)
  check('主按钮 on-primary / primary (暗色)', D.onPrimary, hexToRgb(D.primary))
  check('主按钮 hover on-primary / strong', D.onPrimary, hexToRgb(D.primaryStrong))
  check('错误 danger / 玻璃表面 (暗色)', D.danger, darkSurface)
  check('成功 success / 玻璃表面 (暗色)', D.success, darkSurface)
  check('警告 warning / 玻璃表面 (暗色)', D.warning, darkSurface)

  /* 输出 */
  const modeLabel = (i) => (i === darkStartIndex ? '\n—— 暗色模式 ——' : i === 0 ? '—— 浅色模式 ——' : '')
  console.log('WCAG 对比度审计报告 (Apple Liquid Glass 主题)\n')
  console.log('组合                                   前景色      比值     判定')
  console.log('─'.repeat(72))
  rows.forEach((r, i) => {
    const prefix = modeLabel(i)
    if (prefix) console.log(prefix)
    const flag = r.pass ? ' ✓' : ' ✗ FAIL'
    console.log(
      r.label.padEnd(38) + r.fg.padEnd(12) +
      r.ratio.toFixed(2).padStart(5) + ':1' +
      '   ' + r.grade.padEnd(5) + flag
    )
  })
  console.log('─'.repeat(72))
  console.log(`\n标准: 正文/表头/链接/按钮/禁用控件 ≥4.5:1 (AA), ≥7:1 (AAA); 零豁免严格校验。`)
  console.log(`\n结果: ${rows.length - failed}/${rows.length} 项通过 AA。`)

  if (failed > 0) {
    console.log('\n存在未达标项, 见上方 FAIL 标记。')
    process.exitCode = 1
  }
}

run()
