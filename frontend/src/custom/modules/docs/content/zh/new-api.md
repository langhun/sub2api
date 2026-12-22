<!-- beginner -->
## 1. 准备专用 Key 和渠道信息

本文面向已有 New API 管理权限的人。先在呆瓜 [创建专用 Key](/docs/api-keys) 并 [查模型](/docs/models)，确认分组支持你要转发的协议。在 New API v1.0.0-rc.53 打开左侧 **渠道 → 创建渠道 → OpenAI**。

| New API 渠道字段 | 填写内容 |
| --- | --- |
| Base URL | `https://api.daigua.icu`，由 OpenAI 渠道补上 `/v1/…` 路径。 |
| API Key | 呆瓜分组专用的 Key。 |
| 模型 | 使用这把 Key 实际可见的模型 ID。 |

点击 **从上游获取**，勾选要发布的模型，再点击 **创建渠道**。回到渠道列表记下数字渠道 ID。New API 的下游调用使用它自己签发的令牌。渠道 Key 留在管理员后台。

![New API 的 OpenAI 渠道配置和从上游读取的模型](asset:verified-clients/newapi-channel.png "New API v1.0.0-rc.53 · 实际运行界面（本地测试）")

## 2. 按实际协议分别验证

先用呆瓜 Key 直测 [Chat](/docs/chat-completions) 或 [Responses](/docs/sdk-openai)，然后从你的客户端使用 New API 令牌发送同一条短消息。成功时两条链路都有回复。用本站 [使用记录](/usage) 核对实际到站的路径。

## 3. 只有需要时才做协议转换

如果下游只会发 `/v1/chat/completions`，而渠道目标要求 `/v1/responses`，查看当前 New API 版本的 **系统设置 → 模型 → 全局模型配置** 是否具备 Chat Completions 转 Responses。具备时，关闭该渠道和全局的请求体透传，仅对刚才验证的渠道 ID 及确切模型启用转换。支持哪些字段以该版本 [官方文档](https://docs.newapi.pro/en) 与后台显示为准。

![全局模型配置中的单渠道转换策略 JSON](asset:verified-clients/newapi-policy.png "New API v1.0.0-rc.53 · 本地实测的转换策略设置")

## 4. 用 New API 下游令牌验证转换

在 New API 左侧 **API 密钥** 创建令牌，并让令牌所属分组能使用刚配置的渠道。下面以本地 New API 为例。把 `127.0.0.1:13714` 换成你的 **New API** 地址，把模型 ID 换成该渠道开放的模型。请把下游令牌放进当前终端的 `NEW_API_TOKEN` 环境变量。

```bash
curl -sS http://127.0.0.1:13714/v1/chat/completions \
  -H "Authorization: Bearer $NEW_API_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_MODEL_ID","messages":[{"role":"user","content":"Reply only OK"}],"stream":false}'
```

- 普通请求应返回 HTTP 200 和 Chat JSON。回复文字在 `choices[0].message.content`。
- 测试流式时，把 `"stream":false` 改为 `"stream":true`，并在 `curl` 后加 `-N`。应陆续收到 `chat.completion.chunk`，最后看到 `[DONE]`。
- 到呆瓜 [使用记录](/usage) 按时间、密钥和模型核对。转换生效时，两种请求的入站端点都是 `/v1/responses`。在测试环境关闭转换后，同样的普通请求会以 `/v1/chat/completions` 到站。

<!-- reference -->
## 转换策略示例与排查

下方字段已对照 New API v1.0.0-rc.53 的全局模型配置源码。界面提供策略 JSON 时可填写下方配置。把 `123` 改成真实渠道 ID，把模型替换成真实入站 ID。模型 ID 若含正则特殊字符，需要在规则中正确转义。


```json
{
  "enabled": true,
  "all_channels": false,
  "channel_ids": [123],
  "model_patterns": ["^REPLACE_WITH_MODEL_ID$"]
}
```

- 仍然到站为 Chat。核对两级透传开关、真实渠道 ID 和模型匹配。
- 404/405。到站路径是否出现了 `/v1/v1`。
- 401。确认下游令牌和呆瓜渠道 Key 分别填在各自位置。
- 版本不提供转换界面。继续使用该渠道原生支持的协议，且记录版本。
