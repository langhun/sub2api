# 2026-10-13 Git 分支与生产性能审计

## 范围与结论

本次核对了本地 Git 历史、`langhun/sub2api` 远程分支、当前上游主线，并通过 Netcatty 对 `HostDzire-LA` 做只读性能检查。生产未改配置、未重启、未清理数据，也未再次部署。

截至本次采样，证据不支持“服务器 CPU、内存、磁盘或基础网络已饱和”。网站变卡的根因尚未完全定位；更值得追踪的是上游请求被取消/失败时的应用层延迟与重试。仅凭当前快照不能判定所有用户请求都正常。

## Git 状态与分支整理

- 开始时工作树干净，当前分支 `main` 为 `41fc355a4`，相对旧的 `personal/main` 领先 666 个提交。`personal` remote 指向 `https://github.com/langhun/sub2api.git`，并非另一个个人仓库。
- 远程旧 `main` `42bc7f6cf` 是上游主线的祖先。fetch 后的 `upstream/main` 为 `ab80abc6d`，较之前合并的 `3a6fd1c9d` 又前进 228 个提交。
- 本地 `main` 已整理为精确跟踪 `upstream/main`，当前 SHA `ab80abc6d`。通过显式 refspec 将它快进推到 langhun 的 `main`，服务器回报 `42bc7f6cf..ab80abc6d`；无 force push，旧提交仍在祖先链中。
- 原下游产品线保存在 `codex/product-20261013`，并入最新上游后提交为 `0fb97d994`。该分支已推送到 langhun；推送后 fetch 核对时本地与远程产品分支均为 `0fb97d994`。
- 旧产品 tip `41fc355a4` 另存并推送到 `archive/main-before-upstream-20261013`，为直达备份引用。
- 旧产品线与新上游同改的 3 处前端冲突已手工合并：保留本地请求竞态保护/自定义时间范围，同时接入上游账号名映射、分组多语言和统一 API 错误提取。上游新增测试的两个模块 mock 改为部分 mock，并通过对应 4 项测试。
- 没有删除 langhun 原有 backup、codex、release、sync 分支；不确定用途的历史引用予以保留。两个额外 detached release worktree 在审计时干净，未删除。
- 上游测试 mock 修复已包含在合并提交 `0fb97d994`。本审计报告提交为 `82db21f64`；报告提交后向 GitHub push 连续遇到连接重置/超时，最近一次成功核对的远程产品分支仍为 `0fb97d994`。因此本报告提交当前只在本地，产品分支本地 ahead 1。`main` 仍只跟踪上游。

## 服务器现场证据

采样窗口：2026-10-13 11:18 至 11:25（北京时间），通过新建 Netcatty 会话，只读检查。

- 主机 4 vCPU；load average `0.09 / 0.17 / 0.16`；CPU PSI 为 0。短时 `vmstat` 中 CPU idle 约 96-99%，I/O wait 为 0，无 swap 活动。
- 内存约 5.8 GiB，available 约 4.1 GiB，无 swap。根盘使用 25%，inode 使用 3%。CPU、memory、I/O PSI 未显示资源争用。
- `sub2api.service` 为 `active/running`，PID `2108346`，`NRestarts=0`；RSS 约 233-245 MiB，线程 12、FD 183。未发现近期服务 OOM、panic 或内核 OOM；内核记录中的 Docker 编译容器 OOM 是 2026-09-23 历史事件。
- 当前 Docker 观察：PostgreSQL 约 1.70 GiB（容器内 29.35%）、CPU 约 4.53%；Redis 约 82 MiB；OpenResty 约 136 MiB。磁盘与容器资源未接近上限。PostgreSQL 快照为 active query 1、deadlocks 0、temp bytes 0；这不是慢查询历史统计。
- 服务本机 `/health` 10 次约 0.41-0.74 ms；根路径 5 次约 0.42-0.63 ms。它们只能证明本机探测路径很快，不能代表登录后页面、API 或模型请求时延。
- 网关 ping 平均约 0.385 ms，公网 DNS IP ping 平均约 1.419 ms，两者丢包 0%；eth0 RX/TX errors 和 drops 均为 0。20 秒采样 TCP `RetransSegs` 增加 173，但无 `InErrs`、listen overflow/drop、RcvQDrop 或 backlog drop 增量。由于缺少流量归一化和持续样本，这一增量不足以归因为网络故障。
- 对一个上游域名的 5 次 TLS 样本：DNS 8-10 ms、connect 35-37 ms、TLS 70-84 ms、TTFB 0.16-0.42 s，响应均为 302。此样本不代表模型生成 API 的稳定性或高峰时网络质量。
- 当前服务 PID 的 journal 从启动时间起约 5,005 行，错误行约 50 条；观察到 token refresh due 794 条、refresh success 397 条、客户端分组不兼容 503 共 19 条、上游 `context canceled` 共 23 条、Drive API scope 403 共 2 条。无 panic。OpenResty 容器日志文件最后修改时间为 2026-08-17，不能用它判断本次公网请求延迟。

## 代码侧性能审阅

- 最近生产提交 `41fc355a4` 的最终修复只涉及订单页前端筛选与测试，没有改后端请求热路径。
- `9da6be8aa` 的主动探测后端变化仅调整事实查询上界是否包含边界时间，不改变探测频率或调度。
- `7c9e4516a` 在上游瞬时故障路径增加有限快速重试，再切换账号；可在上游故障时增加少量单请求尾延迟/尝试次数，不影响正常成功路径。依据：`backend/internal/service/openai_gateway_upstream_errors.go`、`backend/internal/handler/openai_gateway_handler.go`。
- token refresher 静态实现使用分页、有限 worker/QPS 和单次超时；代码没有显示无界刷新循环。日志数量本身不能证明它造成卡顿。
- 源码默认连接池上限偏大：DB max-open/max-idle 为 256/128，Redis pool size 为 1024/min idle 128，HTTP upstream 默认 idle 总数 2560、每主机 idle 120、每主机连接上限 1024，response header timeout 默认 600 秒。这些是源码默认，不等于线上有效设置或当前实际连接数；慢/失联上游在较长头部等待期间可能占用请求资源。需对照服务实际配置和连接池运行指标再判断。
- 现有 Ops collector 未暴露完整 DB pool wait 与 Redis pool timeout/miss 观测。缺少请求级排队、上游 DNS/connect/TLS/header/TTFT 分段延迟时，无法从现有监控把应用等待和远端等待分开。

## 性能判断

**高置信：** 本次采样时主机没有 CPU、内存、磁盘或本机网络接口饱和；服务没有重启。基础 ping 与网卡计数也不支持持续链路丢包结论。

**中等置信候选：** 如果用户感知主要发生在模型/上游请求，日志中的取消、有限故障重试或上游不稳定可增加尾延迟。客户端分组不兼容的 503 是明确错误，但更像配置/客户端类型不匹配，不能单独解释全站变卡。Token refresh 活动值得关联 CPU、请求等待和时间戳，但当前没有因果证据。

**尚未确定：** 卡顿发生的页面/API、用户范围、时间段、浏览器网络 waterfall、OpenResty 当前访问时延、DB/Redis 连接池 wait、慢查询，以及具体上游请求阶段时延均未取得。没有这些数据，不能声称已定位网络、服务器配置或代码根因。

## 验证与限制

- `pnpm typecheck`：通过。
- `pnpm lint:check`：通过。
- 全量 Vitest 在限制 worker 后完成：459 个测试文件、3,330 项断言通过；有 1 个 suite 因新上游测试整体 mock `vue-i18n`/`featureFlags` 导致缺失其他导出而无法收集。修复为部分 mock 后，该 suite 的 4 项定向测试通过；没有再次重跑完整 460 文件套件。因此不能把最终完整全套标记为全绿。
- Go `go test -p 1 ./...` 已覆盖并通过多个入口、handler、routes、custom Overlay（含 invoice）等包；Windows 出现 `VirtualAlloc errno=1455`，`cmd/profit-preview` 和 `internal/service` 编译/测试未完成。全量 Go 结果不通过，原因表现为虚拟内存/页面文件不足，而非已确认的断言失败。
- 未运行生产构建或浏览器登录态验收；本轮目标是 Git 整理和只读性能审计，不是发布验证。
- 已完成的远程 push：langhun `main`、产品分支至 `0fb97d994`、`archive/main-before-upstream-20261013`。最终报告提交 `82db21f64` 因 GitHub 网络连接重置尚未推送；需网络恢复后执行 `git push personal codex/product-20261013:refs/heads/codex/product-20261013` 并确认远端 SHA。


## 后续建议

1. 用户提供卡顿页面/API、发生时间（含时区）、是否所有用户都受影响，以及浏览器 waterfall 或 request ID；对照同一时间的 OpenResty access log、应用请求耗时和上游错误日志。
2. 为慢请求关联 request ID，分别记录排队、DB/Redis、上游 DNS/connect/TLS/header/首 token 与总耗时；先补观测，不先扩大连接池或调整超时。
3. 在有足够 Windows commit/pagefile 或 Linux CI runner 的环境完成 Go 全量测试和生产构建；仅在完整验证后考虑生产变更。
