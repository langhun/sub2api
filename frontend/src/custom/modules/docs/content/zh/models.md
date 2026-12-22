<!-- beginner -->
## 用即将配置到软件里的 Key 查模型

登录 [API 密钥](/keys)，确认启用状态和分组。下面的请求只查询列表，把示例 Key 替换为刚才那把。如果 **使用密钥** 为分组提供了不同地址，替换例子中的地址。

**Windows PowerShell**

```powershell
$headers = @{ Authorization = 'Bearer sk-demo-replace-me' }
$result = Invoke-RestMethod 'https://api.daigua.icu/v1/models' -Headers $headers
$result.data | Select-Object -ExpandProperty id
```

**macOS、Linux 或 Git Bash**

```bash
curl -sS 'https://api.daigua.icu/v1/models' -H 'Authorization: Bearer sk-demo-replace-me'
```

看到 `data` 数组后，选一个适合任务的 `id`，原样填到软件的模型框。Gemini 原生客户端用 `GET /v1beta/models` 和 `x-goog-api-key`，返回 `models[].name`（例如带 `models/` 前缀）。调用 URL 时只在 `/models/` 后放模型名称部分。

## 列表里没有目标模型

确认 Key 的分组和协议，检查订阅或分组权限。用相关协议发一条最小消息验证。列表可见性不等同于全部能力已经开放，例如同一模型可能可以处理文本，但不能使用某项工具或图片接口。

<!-- reference -->
## 同名模型与模型映射

客户端提交的是模型 ID。分组可能将对外 ID 映射到实际上游。判断能力以分组配置、站内说明与实际请求结果为准。若同一 ID 的输出表现明显变化，记录协议、时间、模型、分组和请求 ID，便于站点支持核对。
