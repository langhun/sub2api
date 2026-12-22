<!-- beginner -->
## 1. 确认软件名称和版本

TavernAI 与 [SillyTavern](/docs/sillytavern) 是不同项目。先到软件的 **About / 关于**、安装目录或下载页确认项目和版本，再用 [TavernAI 官方仓库](https://github.com/TavernAI/TavernAI) 核对该版是否同时支持自定义 OpenAI 兼容地址、API Key 和模型。若找不到自定义地址，使用 [SillyTavern 的自定义连接](/docs/sillytavern) 或其他明确支持的客户端。

## 2. 按字段含义连接

[创建 Chat 分组的 Key](/docs/api-keys)，并 [获取模型 ID](/docs/models)。在软件的 API 或连接设置中，按下面对照表填字段。

| 看到的字段 | 填写什么 |
| --- | --- |
| Base URL / API Base / Reverse Proxy（如果接受地址前缀） | `https://api.daigua.icu/v1` |
| 完整 Chat Completions 请求地址（仅在明确要求时） | `https://api.daigua.icu/v1/chat/completions` |
| API Key | 上一步创建的呆瓜 Key |
| Model | 从模型列表中复制的准确 ID |

## 3. 发送一条短消息

保存设置，开一个新聊天并发送「只回复 OK」。成功时聊天有回复，本站 [使用记录](/usage) 可用于核对。遇到 404，检查软件是否重复拼路径。401 时检查 Key 和分组。仍然没有回复时，用 [Chat 最小请求](/docs/chat-completions) 验证，并记录客户端的版本、最终路径和 `X-Request-ID`。

<!-- reference -->
## 地址字段有版本差异

有些版本把 Reverse Proxy 当作地址前缀，有些要求完整请求地址。以该版本说明和最终请求为准。最终 Chat 请求应到达 `/v1/chat/completions`。
