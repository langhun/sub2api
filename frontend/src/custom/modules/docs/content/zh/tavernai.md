<!-- beginner -->
## 1. 确认你打开的是 TavernAI 2

本文用 Windows 便携版 TavernAI 2 v2.5.3 实测。[官方发布页](https://github.com/TavernAI/TavernAI/releases/tag/v2.5.3) 提供对应安装包。如果你用的是 [SillyTavern](/docs/sillytavern)，请打开它自己的教程。

先 [创建一把支持 Chat Completions 的呆瓜 API 密钥](/docs/api-keys)，并 [查询可用模型 ID](/docs/models)。

## 2. 在 AI Provider 菜单填写连接

点击侧栏底部的 **AI Provider**，打开 **AI Provider Connection**。

| 界面字段 | 填写内容 |
| --- | --- |
| Provider | `Custom` |
| Base Provider | `OpenAI` |
| API Address | `https://api.daigua.icu`。填写站点根地址，保持 **Use direct API address** 关闭，让客户端追加选中的接口路径。 |
| Model Endpoint | `Chat Completions API (/v1/chat/completions)` |
| Model ID | 从模型列表复制的准确 ID。**Load** 也可以读取当前密钥的模型列表。 |
| API key | 刚创建的呆瓜密钥。 |

![TavernAI 2 自定义供应商和连接检查成功状态](asset:verified-clients/tavernai.png "TavernAI 2 2.5.3 · 实际运行界面（本地测试）")

## 3. 执行连接检查

取消勾选 **Skip connection check**，再点击 **Connect**。成功时显示 **Connection established**。然后打开或新建一个聊天，发送短消息。可以到本站 [使用记录](/usage) 确认用到的密钥和模型。

<!-- reference -->
## 对照实际请求路径

在上述设置下，聊天请求应到达 `/v1/chat/completions`。若是其他版本，先核对地址输入框要求的是前缀还是完整接口，并检查最终路径。遇到 401 核对 Key，遇到 404 检查路径和模型。可以用 [Chat 最小请求](/docs/chat-completions) 测试同一把 Key。
