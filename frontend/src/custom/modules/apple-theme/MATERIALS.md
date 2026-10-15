# 玻璃材质与分层验证

## 设计依据

2026-10-15 查阅：

- Apple WWDC25《Meet Liquid Glass》：https://developer.apple.com/videos/play/wwdc2025/219/
  - 导航与控件构成内容上方的功能层；避免玻璃层反复叠加。
  - Regular 材质重视阅读；Clear 有更严格的背景和文字要求。
  - 固定栏下方的滚动内容应被柔化，不能保留可辨识的重影。
- rdev/liquid-glass-react：https://github.com/rdev/liquid-glass-react
  - 区分磨砂、折射、色散、交互弹性，不能只靠透明度声称实现完整 Liquid Glass。
  - README 提示 Safari/Firefox 的位移效果存在限制。本轮只借鉴材质原则，不引入 React 依赖或折射滤镜。

当前实现是动态流体背景上的 CSS 毛玻璃，不宣称等同于 Apple 原生 Liquid Glass。

## 材质约束

- 页面、侧栏和顶栏共享 `--ui-material-rgb`。浅色使用中性白，深色使用 `34 38 47`；不为侧栏另设青灰色或额外增饱和。
- 内容、导航、固定列按各自职责调整透明度，背景流体提供环境色。不同位置可以有自然的透底差异。
- 导航共用 `--ui-nav-filter`；固定列和表头共用 `--ui-sticky-filter`。
- 表头材质仅绘制在单元格上，`thead` 不再重复叠加白色/深色背景。
- 包含 `.table-wrapper` 的卡片祖先保留填色，但不施加 `backdrop-filter`。2026-10-15 在本机 Edge 验证，祖先与固定列同时模糊时，底下的滚动文字会清晰透出；只在固定单元格模糊时才能正常柔化文字。
- 增强对比度或减少透明度时，导航与固定单元格使用不透明底色并停止模糊。

## 浏览器回归步骤

使用本地 mock 登录态，在 `/keys`、`/admin/ops`、`/admin/usage` 验证：

1. 分别选择浅色/深色；视口使用 `1280x800` 和 `390x844`。
2. 对比侧栏与顶栏的 computed background/filter；二者应一致。右侧内容与导航应共享材质基色。
3. 横向滚动密钥表格，让用量文字穿过固定操作列下方。上层按钮应清晰，底下只保留模糊色调，不能辨认金额或字形。
4. 核对表头只绘制一次底色；表格卡片祖先的 computed backdrop-filter 应为 `none`，固定单元格为 `blur(20px)`。
5. 检查行选择、创建密钥弹窗、手机菜单打开和导航后关闭。
6. 模拟 `prefers-contrast: more`，检查固定单元格变为不透明、filter 为 `none`。

2026-10-15 本地验收覆盖以上 12 组页面组合，浏览器 error 为 0；截图与脚本保存在忽略目录 `.codex/artifacts/glass-materials-20261015/` 和 `.codex/verify-glass-materials.cjs`。本轮未做 Safari/Firefox 验收，未部署生产。
