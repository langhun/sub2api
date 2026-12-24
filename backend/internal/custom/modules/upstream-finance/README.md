# 管理员上游余额与倍率

## 数据来源与边界

本模块只读。账号列表 `AccountsView.vue` 挂载 `UpstreamBalanceCell.vue`，倍率列由 `upstream-billing-probe/accountExtension.ts` 挂载 `UpstreamBillingRateCell.vue`。两者通过 `useUpstreamFinance.ts` 合并读取，`api.ts` 调用 `/api/v1/custom/admin/upstream-finance` 下的 `GET /balances?account_ids=…`、`GET /accounts/:id/balance` 和 `GET /accounts/:id/rate`。单账号手动刷新仍使用 `refresh=1`。后端由 `internal/custom/runtime.go` 注册，`module.go` 查询账号并执行出站策略，`balance.go` 管理快照，`balance_fetch.go` 识别协议。

| 管理页数值 | 上游字段与单位 | 处理 |
| --- | --- | --- |
| Sub2API 钱包 | `/v1/usage`，兼容 `/usage`，钱包模式的 `balance`，协议默认 USD | 保留零余额。仅显式 `wallet` 模式可用 `remaining` 兼容旧版 |
| Key 剩余额度 | `quota_limited` 的 `remaining` 或 `quota.remaining` | 只写 `key_quota`。只有速率窗口时不推算总额度 |
| 订阅剩余 | `unrestricted` 有 `subscription` 时的 `remaining` | 零表示已用完，−1 表示未配置限额。单独返回 `subscription_remaining` 或 `subscription_unlimited` |
| New API 钱包 | `/api/usage/token/` 的 `data.user_quota.total_available` | 需要上游版本支持且 Key 已开启「允许查询用户额度」。缺少此字段时不能据此推断钱包 |
| New API Key 额度 | `data.total_available` 和 `unlimited_quota` | 与钱包分别读取，Key 不限额仍可有有限钱包 |
| 最近实扣倍率 | `/api/log/token` 时间最新的 `type=2` 消费记录 | 优先取 `other.user_group_ratio`，−1 或缺失时取 `group_ratio`。0 有效。兼容 JSON 字符串与对象。超过 24 小时标注历史实扣 |
| 消费分组公开倍率 | 匿名 `/api/pricing` 顶层 `group_ratio` | 仅按上述记录的具体分组匹配，跳过空分组和 auto。单独返回 `public_group_rate`、读取时间或失败原因，不猜默认组，不套用模型单价 |

New API 金额换算依据匿名 `/api/status`。USD 为原始额度除以 `quota_per_unit`，CNY 再乘 `usd_exchange_rate`，CUSTOM 再乘 `custom_currency_exchange_rate`。TOKENS 或参数不全时保留原始额度单位。汇率与分组倍率独立。

原有 Sub2API 倍率仍由 `AccountRateCell.vue` 和 `/admin/accounts/:id/upstream-billing-probe` 处理。它读取 `/v1/sub2api/billing`，根据分组、用户覆盖与高峰规则展示生效倍率。原有同步开关决定是否把经校验的 `resolved_rate_multiplier` 写入账号成本倍率。账号成本倍率、站内用户计费和上游公开报价各自独立。此模块不改声明快照、排序、定时探测、路由、账号成本或用户扣费，无需迁移或新增配置。

## 读取与失败处理

- 仅主 API Key 账号且有显式 Base URL 才可读取。沿用白名单、HTTP、私有地址与代理限制。凭据只发给配置路径下的私有接口，请求不跟随重定向。余额上限 256 KiB，日志和公开报价各 4 MiB。
- 余额和并发任务按规范化地址、Key 指纹和实际代理隔离。同站不同 Key 首次需要分别读取。相同凭据仍合并。匿名换算和价格数据按地址和线路共享 5 分钟。
- 列表只对缺失快照排队，后台同时最多 4 项，队列上限 200，进程保留最多 1024 份余额。5 分钟后提示过期，页面时钟不会触发上游请求。手动刷新优先使用已识别协议。Sub2API 主路径仅请求一天的统计窗口。
- 成功手动刷新冷却 30 秒，失败至少 15 秒冷却。429 默认 60 秒，429 或 503 支持 Retry-After 秒数与 HTTP 日期，上限 1 小时。刷新失败保留上次可用金额和读取时间，标记 `refresh_failed`，另记 `checked_at`。鉴权拒绝、限流、接口缺失及格式错误有独立原因。已有快照需手动刷新，重启或淘汰后按需重建。
- 仅手动请求 New API 倍率时读日志和可选公开价。公开价失败不影响消费记录。两者都无法证明下一次请求的实际倍率。

## 核对依据

核对 kiss-kedaya/sub2api 的 22 个分支，默认分支 main 位于 [0269a1dd5](https://github.com/kiss-kedaya/sub2api/tree/0269a1dd5e9b5d7cc4b970897f9e7512aa745818/backend/internal/service)。参考 `upstream_billing_probe.go` 的协议识别、`upstream_balance_probe.go` 的统计窗口与额度分类、`upstream_kind_probe.go` 和 `upstream_balance_newapi.go` 的字段与身份隔离。相关历史包括 [6d9d36803](https://github.com/kiss-kedaya/sub2api/commit/6d9d36803)、[4a4b8c8ce](https://github.com/kiss-kedaya/sub2api/commit/4a4b8c8ce)、[ef8586fc8](https://github.com/kiss-kedaya/sub2api/commit/ef8586fc8)、[5b089709b](https://github.com/kiss-kedaya/sub2api/commit/5b089709b)。本地只在自定义模块实现相应逻辑，未移植调度、告警和自动停用。

另核对 [New API 3ed5604e3](https://github.com/QuantumNous/new-api/tree/3ed5604e31c6f1275f904b11a0fb4f4cf76a9024) 的 `controller/token.go`、`misc.go`、`log.go`、`pricing.go`、`billing.go` 和 `service/log_info_generate.go`。兼容账单接口受站点显示设置影响，可能报告 Key 限额、账户总额、本币、原始额度或一亿不限额标记。未采用该接口推算钱包，也不按固定 500000 换算。

本地回归使用 HTTP 模拟服务和 Vue 组件。真实站点验收需使用获授权的测试 Key，分别核对上游控制台钱包、Key 额度、订阅和对应时间的消费日志，检查公开报价是否对匿名访问开放。
