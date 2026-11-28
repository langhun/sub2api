# 上游财务与计费探测 Overlay 收敛实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为 NewAPI 历史倍率查询增加安全的缓存与刷新保护，并把自定义上游计费探测的业务逻辑迁入 Overlay，同时保留现有 API、账号快照和前端行为。

**Architecture:** `upstream-finance` Overlay 负责余额与历史倍率观测，其中历史倍率用凭据指纹隔离的有界 TTL 缓存和 singleflight。新增 `upstream-billing-probe` Overlay 模块拥有设置、调度、协议、倍率同步、路由和界面；核心仅提供通用模块生命周期/挂载及受限账号读取、条件更新、审计能力。

**Tech Stack:** Go, Gin, PostgreSQL, Vue 3, TypeScript, Vitest, Go test, Vite.

**Spec:** `docs/superpowers/specs/2026-11-28-upstream-finance-overlay-design.md`

## Global Constraints

- 不连接生产、不部署、不切换服务。
- 保持既有 `/admin/accounts/upstream-billing-probe/*` API 与 JSON 字段兼容。
- 保持 `accounts.extra` 中 `upstream_billing_probe`、`upstream_billing_probe_enabled`、`upstream_billing_rate_sync_enabled` 键兼容，不新增迁移。
- 自动倍率同步必须继续要求全局探测开关、账号探测开关和账号倍率同步开关同时启用。
- NewAPI 最近消费日志倍率只作为历史观测，不作为当前倍率或自动写回依据。
- API Key 不得进入缓存键明文、日志、审计或错误响应。
- 每个任务只暂存并提交本任务文件，中文 Conventional Commit；保留 `artifacts/overlay-pre.json` 和 `artifacts/overlay-post.json`。

---

### Task 1: 为 NewAPI 历史倍率查询增加缓存与刷新保护

**Files:**
- Modify: `backend/internal/custom/modules/upstream-finance/module.go`
- Modify: `backend/internal/custom/modules/upstream-finance/newapi_rate.go`
- Test: `backend/internal/custom/modules/upstream-finance/newapi_rate_test.go`
- Test: `backend/internal/custom/modules/upstream-finance/module_test.go`
- Modify: `frontend/src/custom/modules/upstream-finance/useUpstreamFinance.ts`
- Test: `frontend/src/custom/modules/upstream-finance/__tests__/UpstreamBillingRateCell.spec.ts`

**Interfaces:**
- `Module.getRate` 是 HTTP 查询入口；保留响应 JSON 不变。
- `fetchNewAPIRate(ctx, root, headers, account)` 保持纯回源职责，缓存与刷新策略由模块方法承载。
- 缓存 key 为规范化 root、proxy ID 与 API Key SHA-256 指纹组合；不把原始 key 存入 key 或 value。
- 缓存方法签名为 `lookupRate(ctx context.Context, account *service.Account, force bool) RateObservation`。

- [ ] **Step 1: 写失败测试**
  - 从以下测试形状扩展现有 fixture，覆盖缓存命中：

```go
func TestNewAPIRateCacheAvoidsDuplicateFetch(t *testing.T) {
    var calls atomic.Int32
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path == "/api/log/token" {
            calls.Add(1)
            _, _ = io.WriteString(w, `{"success":true,"data":[{"type":2,"created_at":1800000000,"other":"{\"group_ratio\":0.08}"}]}`)
        }
    }))
    defer server.Close()
    m := NewModule(financeAccounts{base: server.URL}, localFinancePolicy)
    account, _ := m.accounts.GetByID(context.Background(), 1)
    first := m.lookupRate(context.Background(), account, false)
    second := m.lookupRate(context.Background(), account, false)
    if first.Status != "observed" || second.Status != "observed" || calls.Load() != 1 {
        t.Fatalf("same credential should reuse one rate observation: first=%#v second=%#v calls=%d", first, second, calls.Load())
    }
}
```

  - 连续两次非强制查询同一凭据只请求一次 `/api/log/token`。
  - 强制刷新请求会绕过成功 TTL；并发相同强制刷新合并为一个上游请求。
  - 失败结果进入短冷却，重复查询不立即回源；冷却过期后重新尝试。
  - 相同 root 但凭据或代理不同不得共享倍率结果。
  - 缓存容量超过上限时旧条目被淘汰；序列化、错误响应和日志均无 API Key。
  - 前端成功/失败结果在列表重渲染中复用；手动刷新按钮仍请求刷新，且不会并发连点。

- [ ] **Step 2: 运行新增测试并确认先失败**
  - Run: `go -C backend test ./internal/custom/modules/upstream-finance -run 'TestNewAPIRateCache|TestNewAPIRateRefresh|TestNewAPIRateCredentialIsolation'`
  - Run: `pnpm --dir frontend exec vitest run src/custom/modules/upstream-finance/__tests__/UpstreamBillingRateCell.spec.ts`
  - Expected: 后端命中“无缓存重复请求/并发请求未合并”失败，前端刷新行为回归测试失败。

- [ ] **Step 3: 实现 Overlay 缓存**
  - 增加独立倍率 cache、singleflight 与 per-key refresh throttle，不复用余额状态字段。
  - 对成功观察采用 5 分钟 TTL，对不可用状态采用 15 秒冷却，强制刷新间隔至少 30 秒；冷却期内强制刷新返回最新缓存结果而不回源。
  - 用有界 map 清理过期条目并淘汰旧条目；只将缓存时间戳与安全的 `RateObservation` 存入 value。
  - 前端在账号页面会话缓存倍率数据并防重复刷新；不把凭据或敏感结果写入浏览器持久化存储。

- [ ] **Step 4: 运行测试并检查安全边界**
  - Run: `go -C backend test ./internal/custom/modules/upstream-finance`
  - Run: `pnpm --dir frontend exec vitest run src/custom/modules/upstream-finance/__tests__/UpstreamBillingRateCell.spec.ts`
  - Expected: 缓存、刷新、凭据隔离、失败冷却与现有额度显示测试通过；静态检查确认 key 使用摘要。

- [ ] **Step 5: 提交本任务**
  - Run: `git add backend/internal/custom/modules/upstream-finance/module.go backend/internal/custom/modules/upstream-finance/newapi_rate.go backend/internal/custom/modules/upstream-finance/newapi_rate_test.go backend/internal/custom/modules/upstream-finance/module_test.go frontend/src/custom/modules/upstream-finance/useUpstreamFinance.ts frontend/src/custom/modules/upstream-finance/__tests__/UpstreamBillingRateCell.spec.ts`
  - Run: `git commit -m "fix(上游财务): 缓存NewAPI倍率观测"`

### Task 2: 将计费探测领域逻辑迁入后端 Overlay

**Files:**
- Create: `backend/internal/custom/modules/upstream-billing-probe/module.go`
- Create: `backend/internal/custom/modules/upstream-billing-probe/probe.go`
- Create: `backend/internal/custom/modules/upstream-billing-probe/settings.go`
- Create: `backend/internal/custom/modules/upstream-billing-probe/account_adapter.go`
- Create: `backend/internal/custom/modules/upstream-billing-probe/probe_test.go`
- Create: `backend/internal/custom/modules/upstream-billing-probe/settings_test.go`
- Modify: `backend/internal/custom/runtime.go`
- Modify: `backend/internal/custom/routes.go`
- Modify: `backend/cmd/server/wire.go`
- Modify: `backend/cmd/server/wire_gen.go`
- Modify: `backend/internal/service/upstream_billing_probe.go`
- Modify: `backend/internal/service/account_test_service.go`
- Modify: `backend/internal/service/leader_lock.go`
- Modify: `backend/internal/service/wire.go`
- Modify: `backend/internal/handler/admin/account_handler.go`
- Modify: `backend/internal/handler/admin/account_upstream_billing_probe.go`
- Modify: `backend/internal/handler/admin/account_upstream_billing_rates.go`
- Modify: `backend/internal/handler/wire.go`
- Modify: `backend/internal/server/routes/admin.go`
- Test: `backend/internal/handler/admin/account_upstream_billing_probe_test.go`

**Interfaces:**
- Overlay `Module` 对外提供 `RegisterRoutes(admin *gin.RouterGroup)`, `Start()`, `Stop()` 和现有 settings/probe 请求所需的公开方法。
- 探测核心消费 Overlay 定义的窄 ports：账号读取、到期账号列表、快照/倍率条件更新、全局设置读写、Leader 锁、HTTP 探测器和审计记录器。
- 若现有测试传输层缺少调用能力，可在共享 `AccountTestService` 仅暴露通用 URL policy 校验、TLS profile 解析和代理/TLS HTTP dispatch；不得把探测 URL、协议、认证头或响应解析放进 service。Leader 锁 seam 只提供通用 singleton lock 能力。
- 核心 handler 不再持有探测业务 Service；旧 API 由 Overlay 直接注册到相同管理员路由路径。
- Overlay 提供原有批量倍率快照读取与 ETag 响应；路由地址、`If-None-Match` / `304` 行为保持不变。

- [ ] **Step 1: 将现有 service 测试用例迁移为 Overlay 模块测试**
  - 逐项保留 `backend/internal/service/upstream_billing_probe_test.go` 与 `upstream_billing_probe_multiplatform_test.go` 中已有测试覆盖：配置默认/校验、协议成功/失败、平台域名过滤、手动批量限制、退避、Leader 锁、并发 singleflight、身份变化和倍率范围。
  - 先在 Overlay 包创建针对导出/未实现 ports 的测试，确认目标行为缺失时失败。

- [ ] **Step 2: 运行 Overlay 目标测试确认失败**
  - Run: `go -C backend test ./internal/custom/modules/upstream-billing-probe`
  - Expected: package 不存在或缺少模块行为测试所需实现。

- [ ] **Step 3: 移入探测设置、协议、调度与状态机**
  - 将 `upstream_billing_probe.go` 的业务类型、解析与计算、设置归一、单次/批量探测、退避与调度迁入 `custom/modules/upstream-billing-probe/`。
  - 所有账号操作、设置读写、分布式锁及 HTTP 发起通过构造时注入 ports；Overlay 不依赖核心 handler 类型。
  - 删除 `backend/internal/service/upstream_billing_probe.go` 中业务实现，保留仅被其他上游组件实际使用的中性契约后将其重命名为无 feature 命名的通用接口/类型。

- [ ] **Step 4: 将路由与运行生命周期改为 Overlay 注册**
  - 在 custom runtime 构造模块并在后台服务启动/关闭时调用其生命周期。
  - 将原 handler 方法转换为 Overlay Gin handlers，保留原 HTTP methods、paths、status、错误 code 与 JSON envelope。
  - 更新 Wire provider；运行 `go -C backend generate ./cmd/server` 生成 `wire_gen.go`，不手改生成文件。
  - 不在 handler/service 内重新实现探测规则。

- [ ] **Step 5: 运行后端探测、路由与 Wire 测试**
  - Run: `go -C backend test ./internal/custom/modules/upstream-billing-probe ./internal/handler/admin ./cmd/server`
  - Expected: 新模块测试、既有路由兼容测试和构建通过。

- [ ] **Step 6: 提交本任务**
  - Stage only Task 2 files.
  - Run: `git commit -m "refactor(Overlay): 迁移上游计费探测模块"`

### Task 3: 将账号配置、快照持久化和审计收敛到受限端口

**Files:**
- Create: `backend/internal/custom/modules/upstream-billing-probe/account_adapter.go`
- Create: `backend/internal/custom/modules/upstream-billing-probe/account_adapter_test.go`
- Create: `backend/internal/custom/modules/upstream-billing-probe/audit.go`
- Modify: `backend/internal/custom/runtime.go`
- Modify: `backend/internal/service/admin_account.go`
- Modify: `backend/internal/service/domain_constants.go`
- Modify: `backend/internal/service/account.go`
- Modify: `backend/internal/repository/account_repo.go`
- Modify: `backend/internal/repository/wire.go`
- Modify: `backend/internal/repository/audit_log_repo.go`
- Test: `backend/internal/repository/account_repo_upstream_billing_probe_cas_test.go`
- Test: `backend/internal/service/admin_account_upstream_billing_probe_test.go`

**Interfaces:**
- Account adapter exposes only `GetByID`, bounded `ListDue`, and `CommitProbeResult` operations to the feature package.
- `CommitProbeResult` performs the existing identity/switch/snapshot compare-and-swap and atomically writes snapshot, optional multiplier, scheduler outbox event, and a system audit event.
- Account create/update/bulk-update use a generic registered account extension to normalize, validate, and persist only the three existing Overlay-owned `extra` keys.
- Account ordering continues to expose the existing upstream-rate sort through a generic sort-extension registry; probe-specific SQL/criteria remain defined by the Overlay.

- [ ] **Step 1: Add failing adapter and audit atomicity tests**
  - A matching identity commits the snapshot, optional rate, scheduler event, and `admin.accounts.upstream_billing_probe.rate_sync` audit event atomically.
  - Credential/proxy/switch/snapshot changes reject the CAS and write neither multiplier nor success audit.
  - An audit insert failure rolls back rate/snapshot/outbox.
  - Audit fields contain only account ID, previous/new rate, observation timestamp, outcome/reason; no credential or upstream response body.
  - Create/update/bulk configuration continues to validate API-key account eligibility and preserves unrelated `extra`.

- [ ] **Step 2: Confirm the new tests fail**
  - Run: `go -C backend test ./internal/custom/modules/upstream-billing-probe ./internal/repository ./internal/service -run 'Test.*UpstreamBillingProbe.*(Audit|CAS|AccountExtension)'`

- [ ] **Step 3: Move feature-specific account handling out of core service/repository**
  - Keep repository operations generic; move probe-key policy, identity eligibility, snapshot validity and due-account selection to the Overlay adapter.
  - Expose generic account extension callbacks at the create/update/bulk-update seam; register the probe extension from `custom/runtime.go`.
  - Keep SQL compare-and-swap constrained to current credentials, platform, type, proxy identity, expected snapshot and both switches.
  - Do not alter account scheduling's generic `rate_multiplier` calculation or delete/clear unrelated account `extra`.

- [ ] **Step 4: Record rate synchronization audit in the same transaction**
  - Add a generic repository-level system audit insert capability usable in an existing transaction context.
  - Use a stable action identifier and `actor_role=system`; record only sanitized metadata.
  - A rejected rate proposal emits a separate safe outcome event without changing the multiplier; storage failures are surfaced and do not silently claim a completed synchronization.

- [ ] **Step 5: Run targeted tests and race checks**
  - Run: `go -C backend test ./internal/custom/modules/upstream-billing-probe ./internal/repository ./internal/service`
  - Run: `go -C backend test -race ./internal/custom/modules/upstream-billing-probe ./internal/repository`
  - Expected: transaction rollback and CAS tests pass; if race testing is unavailable due CGO/toolchain, record the exact environment limitation and retain non-race tests.

- [ ] **Step 6: Submit only Task 3 files**
  - Run: `git commit -m "fix(账号): 审计并原子化上游倍率同步"`

### Task 4: 将计费探测管理界面与账号表行为迁入前端 Overlay

**Files:**
- Create: `frontend/src/custom/modules/upstream-billing-probe/AccountRateCell.vue`
- Create: `frontend/src/custom/modules/upstream-billing-probe/accountExtension.ts`
- Create: `frontend/src/custom/modules/upstream-billing-probe/api.ts`
- Create: `frontend/src/custom/modules/upstream-billing-probe/locales.ts`
- Create: `frontend/src/custom/modules/upstream-billing-probe/__tests__/accountExtension.spec.ts`
- Modify: `frontend/src/custom/registry.ts`
- Modify: `frontend/src/views/admin/AccountsView.vue`
- Modify: `frontend/src/components/account/CreateAccountModal.vue`
- Modify: `frontend/src/components/account/EditAccountModal.vue`
- Modify: `frontend/src/components/account/BulkEditAccountModal.vue`
- Modify: `frontend/src/components/account/UpstreamBillingRateCell.vue`
- Modify: `frontend/src/types/index.ts`
- Modify: `frontend/src/api/admin.ts`
- Test: `frontend/src/views/admin/__tests__/AccountsView.lite.spec.ts`
- Test: `frontend/src/components/account/__tests__/CreateAccountModal.spec.ts`
- Test: `frontend/src/components/account/__tests__/EditAccountModal.spec.ts`
- Test: `frontend/src/components/account/__tests__/BulkEditAccountModal.spec.ts`

**Interfaces:**
- `customAccountFormExtensions` normalizes create/edit/bulk account payload fields via a generic extension contract.
- `customAccountCellExtensions` renders the account-table rate cell from Overlay.
- `customAccountSortExtensions` keeps the upstream-rate sort option without embedding billing rules in the core account table.
- `AccountsView.vue` currently owns the account table; use its generic extension mount rather than adding a new table component.
- Core views retain generic extension mount points only; all billing-specific Vue, API, labels, and state move under `src/custom/modules/upstream-billing-probe/`.
- Move the existing `admin.settings.upstreamBillingProbe` and bulk-account `rateSyncWarning` / `rateSyncConflict` locale entries out of upstream locale files into the Overlay module's locale fragments, and register them through `frontend/src/custom/locales.ts`.

- [ ] **Step 1: Add failing Overlay behavior tests**
  - Cover extension registration, account payload normalization and disabling synchronization when probing is disabled.
  - Cover existing rate cell display for OK/unsupported/failed/stale states, manual probe, tooltip and synchronized/current-rate distinction.
  - Cover API client request paths and no duplicate requests while pending.

- [ ] **Step 2: Run frontend targeted tests and confirm they fail**
  - Run: `pnpm --dir frontend exec vitest run src/custom/modules/upstream-billing-probe/__tests__`

- [ ] **Step 3: Move feature API, cell, state, and locales under custom module**
  - Retain existing layout and copy while moving business state and translation entries to Overlay.
  - Remove the moved billing-probe translation entries from `frontend/src/i18n/locales/{zh,en}/admin/{settings,accounts}.ts`; add a regression test proving `mergeCustomAdminLocale` supplies those keys in both languages without replacing upstream sibling settings or account labels.
  - Register extension descriptors through `frontend/src/custom/registry.ts`.
  - Replace all feature-specific logic in core account view/modals with calls to generic extension interfaces.

- [ ] **Step 4: Run targeted tests, type check, and lint**
  - Run: `pnpm --dir frontend exec vitest run src/custom/modules/upstream-billing-probe src/views/admin/__tests__/AccountsView.lite.spec.ts src/components/account/__tests__/CreateAccountModal.spec.ts src/components/account/__tests__/EditAccountModal.spec.ts src/components/account/__tests__/BulkEditAccountModal.spec.ts`
  - Run: `pnpm --dir frontend type-check`
  - Run: `pnpm --dir frontend lint`
  - Expected: all focused tests and static checks pass.

### Task 5: Boundary audit, full verification, local acceptance, and final review

**Files:**
- Modify: Overlay test/guard files only if Task 1–4 verification exposes a boundary regression.
- Test: `backend/internal/custom/**`
- Test: `frontend/src/custom/**`

- [ ] **Step 1: Verify architectural boundary**
  - Search core directories for `upstream_billing_probe`, `UpstreamBillingProbe`, `upstreamBillingProbe`, `admin.accounts.upstreamBilling`, and probe endpoint paths.
  - Any remaining match in core must be a documented generic extension registration, compatibility DTO/serializer, SQL CAS adapter, or route mount; no probe decision/business logic remains.
  - Run existing Overlay boundary test/script and `git diff --check`.

- [ ] **Step 2: Run full targeted verification**
  - Run: `go -C backend test ./internal/custom/modules/upstream-finance ./internal/custom/modules/upstream-billing-probe ./internal/handler/admin ./internal/repository ./internal/service ./cmd/server`
  - Run: `pnpm --dir frontend test:run`
  - Run: `pnpm --dir frontend type-check`
  - Run: `pnpm --dir frontend lint`
  - Run: `pnpm --dir frontend build`

- [ ] **Step 3: Local-only acceptance**
  - Start the project’s independent local preview/test instance using a non-production local database/fixtures.
  - Confirm NewAPI account rate lookups reuse the cache, manual refresh is throttled and responsive, and account/proxy changes do not show stale observations.
  - Confirm probe settings, individual/batch manual probe, account opt-in switches, snapshot display, and successful/failed rate-sync audit rows.
  - Stop the local test instance after acceptance; do not connect to the production DB or HostDzire-LA.

- [ ] **Step 4: Final diff and commit audit**
  - Verify all commits contain only files for this plan and all unrelated/ignored artifacts remain untouched.
  - Use a final code review against the design spec and address any correctness/security finding before reporting completion.
