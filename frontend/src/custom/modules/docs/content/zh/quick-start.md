<!-- beginner -->
## 1. 先拿到三样东西

登录呆瓜后，从左侧打开 [API 密钥](/keys)，点击 **创建密钥**。名称可填「首次测试」。先选厂商，再选支持你要用的模型和协议的分组。保存后复制密钥，再点该行的 **使用密钥** 查看客户端配置。

- 从密钥列表的复制按钮拿到 **API Key**。它相当于给软件用的密码，只在你信任的客户端中填写。
- 从 **使用密钥** 复制对应客户端的 **接口地址**。OpenAI 兼容客户端通常填 `https://api.daigua.icu/v1`。
- 用刚建的密钥查 [模型列表](/docs/models)，复制返回的 **模型 ID**。

![创建密钥弹窗，包含名称、厂商、分组和高级选项](asset:site/create-key.png "呆瓜本地测试实例的真实界面，创建密钥弹窗")

## 2. 选一种方式发送测试消息

- **用已有软件聊天**。在软件中添加自己管理的服务商，选它支持的 [协议](/docs/authentication)，填入地址、Key、模型 ID。初次测试关闭联网、附件和工具，发送「只回复 OK」。
- **用 Windows 终端或其他命令行**。根据软件支持的协议打开 [Chat Completions](/docs/chat-completions)、[Responses 与 OpenAI SDK](/docs/sdk-openai)、[Anthropic Messages](/docs/messages) 或 [Gemini SDK](/docs/sdk-gemini)，复制其中的最小请求。

## 3. 确认成功

聊天软件显示模型回复，或者终端返回 HTTP 200 和一段助手文本。想核对请求用的是哪个分组，可打开 [使用记录](/usage)，按时间和密钥查找。

## 遇到问题

- 找不到分组或模型。确认所选厂商，查 [模型列表](/docs/models)，再向站点支持确认账号能用的分组。
- 页面让你登录或返回一段 HTML。检查客户端是否用了接口地址，尤其是 `/v1` 是否重复或缺失。
- 显示 401、额度不足或限流。打开 [错误码](/docs/errors)，按 HTTP 状态和报错文字排查。

<!-- reference -->
## 接口地址速查

| 客户端 | 配置地址 | 一个完整请求路径 |
| --- | --- | --- |
| OpenAI SDK 与 OpenAI 兼容软件 | `https://api.daigua.icu/v1` | `/v1/chat/completions` 或 `/v1/responses` |
| Anthropic SDK 和 Claude Code | `https://api.daigua.icu` | `/v1/messages` |
| Google Gen AI Python SDK | `https://api.daigua.icu` | `/v1beta/models/{model}:generateContent` |

如果 **使用密钥** 为某个分组提供了专项地址，按照弹窗里的对应客户端配置填写。
