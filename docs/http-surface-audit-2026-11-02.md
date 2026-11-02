# HTTP 入口与登录验证码检查（2026-11-02）

## 线上只读核查

通过当前 Netcatty 的 HostDzire-LA 会话检查源站及公开域名 `api.daigua.icu`，没有执行部署、重启、设置或数据写入。

| 项目 | 核查结果 |
| --- | --- |
| GET `/v1/models` | 401，顶层 `code=API_KEY_REQUIRED`、`message` |
| GET `/v1/models/` | 301 到 `/v1/models`；现场没有复现另一种 `unauthenticated` 错误 |
| GET `/health` | 200 JSON |
| HEAD `/health`、`/v1/models` | 404，确有 GET/HEAD 不一致 |
| `/login`、`/Login`、`/login/` | 200 HTML，没有统一地址 |
| 源站 favicon、sitemap、robots | 缺失文件被 SPA 接管，返回 200 HTML |
| 公开 robots | Cloudflare 托管的文本含 `Allow: /`，不是源站输出 |
| 登录验证码 | 全局 Turnstile 开关开启；前端 LoginView 和后端 Login 都使用它 |

“用户看到不同错误格式”与“当前现场已经复现”必须分开记录，不能为无法复现的现象盲目重写全部协议错误。

## 修复边界

后端策略位于 `backend/internal/custom/modules/http-surface/` 和 `login-captcha/`，前端位于对应的 `frontend/src/custom/modules/`。

- HTTP 服务入口仅增加通用 `custom.WrapHTTPHandler` 挂载，在 Gin 选路和嵌入前端回退之前处理。
- GET/HEAD 对已知 UI 页面执行 301，统一静态段小写及无尾斜杠，保留查询串、动态参数及其大小写。内部 SPA 导航也通过通用 Overlay 钩子 replace 到标准地址。
- 不修改 API/静态资源/未知路径的大小写，不重定向 POST，不改写流式请求；动态页面清单随新增 UI 路由维护。
- HEAD `/health`、`/v1/models`、`/v1/models/` 复用 GET 的鉴权与响应状态并移除正文；其他 HEAD 保持原处理及 ResponseWriter 能力。
- `/favicon.ico` 返回实际 ICO，源自 DaiGua 默认图标，设置正确 MIME、nosniff 和缓存头。
- 本次不发布站点地图。`/sitemap.xml` 明确返回 404 XML，避免返回 200 HTML 假成功。
- 源站 `/robots.txt` 返回真实文本，排除 API、管理和认证路径，不写 `Allow: /`，不宣称 robots 是访问控制。
- Cloudflare 托管 robots 属于边缘配置：本轮没有修改，源站文件上线不等于 Cloudflare 的 `Allow: /` 已删除。

密码登录通过通用 `LoginCaptchaVerifier` 小接口选择 Overlay 策略，未挂载时回退上游原行为。Overlay 复用现有 OAuth/Passkey 动作验证器，仅跳过登录的 Cloudflare Turnstile；腾讯/阿里云验证、密码、限流、TOTP 均保留。前端只修改登录设置投影，不改写共享公开设置。注册、验证码发送、找回密码和签到使用原验证逻辑。

SDK 中英文文档明确 `/v1/models` 的唯一错误契约、标准 Bearer 用法与 HEAD 存活检查方式；既有兼容请求头继续支持。

## 回归中碰到的问题及解决方法

1. 直接在 Gin middleware 修改请求方法或路径不能让已经选中的路由重新匹配，因此使用选路之前的 HTTP 适配器。
2. 给所有 HEAD 请求套正文抑制器会破坏无关 Handler 的 `http.Flusher` 能力。失败回归复现 panic 后，把适配范围限制为上述读取接口和自有静态响应。
3. 上一轮品牌变更后，两处 API 合同仍期待 Sub2API 和空图标。仅将这两处预期同步为已接受的 DaiGua 默认值，没有改运行时业务。
4. 原路由守卫测试夹具遗漏 Vue Router 的 `matched`、`query`、`hash` 字段。补齐真实结构，不往生产代码中加入测试专用绕过。
5. PowerShell 文件路径不能按 Bash 通配写法传给 `rg`；不猜测 `apikey_service.go` 文件名，先用 `rg --files` 或符号搜索定位实际的 `api_key_service.go`。
6. 页面规范化清单必须包含 Vue Router 的静态别名，且静态路径优先于动态前缀。审查发现 `/auth/oauth/callback` 和 `/docs/batch-image` 遗漏后，先用 GET/HEAD 失败回归复现，再补齐清单，避免别名不跳转或把静态路径当动态参数保留大写。

## 验证

- 首先观察到地址规范化、HEAD、缺失资源、登录 Turnstile 的失败回归，再实现修复。
- 前端完整 Vitest：474 个文件、3,609 项测试通过。
- `pnpm lint:check` 和 `pnpm build` 通过，后者包含 Vue/TypeScript 项目检查、语言键检查及生产构建。
- `go test -tags 'unit embed'`：本次两个自定义模块、全部 server/middleware/routes、handler 及其子包通过；AuthService CAPTCHA/Turnstile 定向回归通过。
- `go vet -tags embed`：本次模块、server、handler、service 通过；嵌入前端后端编译通过。
- Overlay 边界检查和 `git diff --check` 通过。
- `golangci-lint run ./...` 无法启动：现有二进制使用 Go 1.26 构建，而仓库要求 Go 1.27.3。此项不能报告为通过。
- 独立本地端口 18738 使用编译后的嵌入前端和模拟公开设置，不连接数据库。实测 301 保留查询参数、GET/HEAD 状态一致、两种 models 地址最终错误相同、ICO 与 XML MIME 正确。
- 浏览器验证 `/Login/?check=AbC#login` 最终为 `/login?check=AbC#login`；登录无验证码，注册仍装载 Cloudflare 组件，返回登录后无挑战。没有创建账号或提交真实密码；页面未见 error 级日志。

本次只做本地修复与提交，没有推送、部署或切换生产。生产仍需独立候选端口、实际配置及登录态验收后才能发布。
