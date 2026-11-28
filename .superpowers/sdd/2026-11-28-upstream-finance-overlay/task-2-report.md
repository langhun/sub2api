# Task 2 实施报告：上游计费探测 Overlay 化

## 结果

- 计费探测设置、协议解析、调度/退避、singleflight 与状态机已迁入 `backend/internal/custom/modules/upstream-billing-probe/`。
- 模块通过窄接口消费账号仓储、设置、探测传输和 Leader 锁；原账号管理 API 路径及 JSON envelope 保留。倍率列表的 `ETag`、`Cache-Control: private, no-cache` 和匹配时 `304` 已由模块直接提供。
- 将模块接入 `custom.Runtime` 生命周期、现有 admin 路由组和 Wire。`wire_gen.go` 由 `go generate ./cmd/server` 生成，没有手工修改生成文件。
- `AccountHandler` 不再持有或调用探测业务服务；旧 handler 文件和对应测试已移除，路由兼容测试迁入 Overlay 模块。
- 在 `AccountTestService` 仅增加通用 URL policy、代理/TLS HTTP dispatch 和 TLS profile 解析 seam；Leader lock seam 仅暴露通用锁能力，不包含计费探测协议或策略。
- 在 `d62302ebd` 之前的提交中，探测实现和两组探测测试文件重命名已提前提交；本任务提交不重复包含该历史变更。

## 验证

通过：

```text
go -C backend test ./internal/custom/modules/upstream-billing-probe ./internal/handler/admin ./cmd/server -count=1
ok internal/custom/modules/upstream-billing-probe
ok internal/handler/admin
ok cmd/server
git diff --check
```

共享 service 测试夹具迁移后，相关定向测试通过：

```text
go -C backend test ./internal/service -run 'Test(BuildAccountForCreateAcceptsTypeSafeAPIKeyWithProbeEnabled|AdminAccount|OllamaCloudUsage|AccountCodexFingerprint)' -count=1
ok internal/service
```

额外执行 `go -C backend test ./internal/service ./internal/repository ./internal/custom/modules/upstream-billing-probe ./internal/handler/admin ./cmd/server` 时，repository、Overlay、admin handler、server 包通过；service 全包执行约 167 秒后返回失败。该命令输出包含极大量测试日志并被工具截断，未能从本次输出确认具体失败测试名，因此不将 service 全包标记为通过。定向相关 service 测试已单独复验通过。

## 边界说明

- `backend/internal/service/upstream_billing_probe_contract.go` 是 Task 3 清理前的临时兼容 DTO/常量/错误契约，供现有账号创建、倍率保护与仓储 CAS 接口继续使用；`AccountAdapter` 只负责在 Overlay 与现有仓储之间转换快照类型。该生产契约尚未泛化或改名，应由 Task 3 按其 brief 收尾。
- `backend/internal/service/account_repository_test_helper_test.go` 保留旧 service 测试文件中被账号生命周期、admin account 和 Ollama usage 测试复用的 in-memory repository/settings fixture；探测行为测试本身已在 Overlay。
- 工作区的 `artifacts/overlay-pre.json`、`artifacts/overlay-post.json` 及前端 locale regression test 属于其他任务/用户数据，本任务未纳入暂存。

## Review 修复（Task 2 follow-up）

- 核心 service 移除了按探测快照解码/计算当前倍率的逻辑，改为通用 `RateObservationEvaluator` 注册与调用接口。`OpenAI` 调度和利润预演共用该接口；Overlay runtime 与 `profit-preview` 命令注册模块实现。快照 freshness、状态告警、`billing_scope=token` 校验以及 `resolved_rate_multiplier × 当前 peak factor` 计算留在 Overlay。
- 锁适配器改用通用 `service.AcquireSingletonLeaderLock`，cache 报错时按既有通用策略回退 PostgreSQL advisory lock；没有可用后端时维持通用的 ungated 行为。
- TDD RED 证据：修复前 service 回归用例在 `effective_rate_multiplier=0.75`、当前 base `0.5`、peak `2` 时得到 `0.75`（预期 `1.0`）；adapter 锁回归用例在 cache 返回 deadline error 后收到 `context deadline exceeded`，且 DB 期望未满足。修复后对应 Overlay evaluator 与 sqlmock fallback 用例通过。
- 修复后验证通过：`go -C backend test ./internal/custom/modules/upstream-billing-probe -count=1`；针对 service rate-observation、OpenAI scheduler rate/cost、profit-preview 的定向测试；`go -C backend test ./cmd/profit-preview -count=1`；`go -C backend test ./internal/service -run '^$' -count=1`；`go -C backend test ./internal/custom ./cmd/server -run '^$' -count=1`；`git diff --check`。
- `-race` 未运行：当前 Windows Go 环境未启用 CGO，Go 返回 `-race requires cgo; enable cgo by setting CGO_ENABLED=1`。
- identity/switch helper 与临时 DTO/key/error contract 保持原状，按 Task 3 brief 后续清理；未纳入本修复。
