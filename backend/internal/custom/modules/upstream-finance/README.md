# NewAPI 最近实扣倍率

账号管理复用已有的“上游倍率”列显示 NewAPI 最近一笔消费日志中的分组倍率，并标注“最近实扣”。这是历史消费证据，不是当前报价；不会写回账号成本、参与自动同步或调度。

实现依据：NewAPI 的 `GET /api/usage/token/` 用于确认协议，`GET /api/log/token` 使用 Bearer Key 返回消费记录。模块选择时间最新的 `type=2` 记录，读取 `other.group_ratio`；有效的 `user_group_ratio`（不为 `-1`，包括 `0`）优先。未消费、无权限、接口关闭、限流、格式错误或响应超限时显示“无法确认”。首次未成功识别协议的 HTTP 错误不会误判为 NewAPI。

按规范化 Base URL 和 API Key 指纹合并查询，内存 TTL 两分钟并用 singleflight 去重；前端余额和倍率共用刷新。余额响应上限 256 KiB，官方最多返回 1000 条的日志使用独立 4 MiB 上限。凭据只放请求头，禁用跳转携带，返回值不包含原始日志。

该功能全部位于 `backend/internal/custom/modules/upstream-finance/` 与 `frontend/src/custom/modules/upstream-finance/`，上游页面只增加一次精确组件导入挂载。模块测试使用本地 HTTP fixture，不代表真实上游已开放接口；生产前仍需独立端口用实际 Key 验收。
