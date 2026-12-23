<!-- beginner -->
## 1. 准备连接信息

先按 [SillyTavern 官方文档](https://docs.sillytavern.app/usage/api-connections/openai/) 确认你的版本能在 **API Connections** 中添加自定义 Chat Completion 服务。创建一把支持 Chat 的 [呆瓜 Key](/docs/api-keys)，保存 [模型 ID](/docs/models)。

## 2. 填入自定义来源

在 SillyTavern 1.20.1 打开顶部插头图标 **API 连接**。将 **API** 设为 **聊天补全**，再将 **聊天补全来源** 设为 **自定义（兼容 OpenAI）**。

| 界面字段 | 填写内容 |
| --- | --- |
| 自定义端点（基础 URL） | `https://api.daigua.icu/v1`。用分组专项地址时看站内 **使用密钥**。 |
| 自定义 API 密钥 | 刚给 SillyTavern 创建的呆瓜 Key。 |
| 输入模型名或可用模型 | 粘贴实际模型 ID，或从成功读取的列表选同一个模型。 |

![SillyTavern 的自定义聊天补全来源、地址、模型及连接状态](asset:verified-clients/sillytavern.png "SillyTavern 1.20.1 · 实际运行界面（本地测试）")

## 3. 确认连接

点击 **连接**，再点 **发送测试消息**。能收到回复后，也可以新建聊天发送「只回复 OK」。能看到聊天回复，再去本站 [使用记录](/usage) 按时间和模型核实。先验证纯文本，再逐项开启角色卡、工具或流式。

## 常见问题

- 列表为空。检查 Key 对应的分组，确认 `/v1/models` 有结果。
- 404。确认地址只到 `/v1`，SillyTavern 会追加 `/chat/completions`。
- 连接成功但没有回复。用 [Chat 原始请求](/docs/chat-completions) 测同一模型，关闭额外功能后重试。仍失败时提供版本和 `X-Request-ID`。

<!-- reference -->
## 兼容设置

第一次连接保留 `Prompt Post-Processing` 默认值。确实收到角色顺序、工具或系统消息的兼容报错时，再按 [官方连接说明](https://docs.sillytavern.app/usage/api-connections/openai/) 调整。旧版或其他分支的字段可能不同，可对照 [TavernAI 指南](/docs/tavernai)。
