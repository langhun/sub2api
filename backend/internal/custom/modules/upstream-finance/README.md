# 上游钱包余额与 NewAPI 最近实扣倍率

Sub2API 使用 `/v1/usage` 的 `mode` 和 `balance` 识别钱包。限额 Key 与订阅独立标识。NewAPI 使用 `/api/usage/token/` 的 `data.user_quota.total_available` 读取钱包，需要上游版本支持并在对应 Key 开启「允许查询用户额度」。`data.total_available` 单独展示为 Key 额度。换算依赖 `/api/status` 提供的展示模式、单位和汇率。缺少可靠参数时展示原始额度单位。

账号管理复用已有的“上游倍率”列显示 NewAPI 最近一笔消费日志中的分组倍率，并标注“最近实扣”。这是历史消费证据，不是当前报价；不会写回账号成本、参与自动同步或调度。

实现依据：NewAPI 的 `GET /api/usage/token/` 用于确认协议，`GET /api/log/token` 使用 Bearer Key 返回消费记录。模块选择时间最新的 `type=2` 记录，读取 `other.group_ratio`；有效的 `user_group_ratio`（不为 `-1`，包括 `0`）优先。未消费、无权限、接口关闭、限流、格式错误或响应超限时显示“无法确认”。首次未成功识别协议的 HTTP 错误不会误判为 NewAPI。

账号列表批量读取已挂载的余额单元格，后端有界并发。按规范化 Base URL、API Key 指纹和代理配置合并查询，成功缓存五分钟，失败缓存十五秒，同一查询的并发请求合并。倍率日志只在手动查询时读取。余额响应上限 256 KiB，最多返回 1000 条的日志使用独立 4 MiB 上限。

财务查询要求账号显式配置 Base URL，并遵循服务端上游白名单、HTTP 和私有地址配置。凭据仅放在请求头，禁止跟随重定向，返回值仅包含提取后的财务字段。

该功能全部位于 `backend/internal/custom/modules/upstream-finance/` 与 `frontend/src/custom/modules/upstream-finance/`，上游页面只增加一次精确组件导入挂载。模块测试使用本地 HTTP fixture，不代表真实上游已开放接口；生产前仍需独立端口用实际 Key 验收。
