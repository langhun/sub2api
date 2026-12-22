<!-- beginner -->
## 先选要装的软件

已有能配置自定义 API 的软件时，可以直接看 [第一次调用](/docs/quick-start)。下面三款在终端中使用。Windows 打开 **PowerShell**，macOS 打开 **终端**。请按官方页面选择适用于你系统的安装方法和前置版本。

| 软件 | 官方安装说明 | 安装后检查 |
| --- | --- | --- |
| Codex CLI | [OpenAI 安装说明](https://developers.openai.com/codex/cli) | `codex --version` |
| Claude Code | [Anthropic 安装说明](https://code.claude.com/docs/en/setup) | `claude --version` |
| Gemini CLI | [Google 官方仓库](https://github.com/google-gemini/gemini-cli) | `gemini --version` |

1. 在官方说明中按当前系统复制安装命令，等终端运行完成。
2. 关闭这个终端窗口，重新打开，再执行表里的检查命令。
3. 能看到版本号后，按 [编程客户端](/docs/grok-cli)、[Claude Code](/docs/sdk-anthropic) 或 [Gemini 接入](/docs/sdk-gemini) 填本站地址和密钥。

## 命令找不到怎么办

重新打开终端。确认你把命令装在同一环境中，例如 Windows PowerShell 和 WSL 是不同环境。使用 npm 安装时，先确认 `node --version` 和 `npm --version` 能返回版本，并满足官方要求。

<!-- reference -->
## 发给支持人员的信息

附操作系统、安装方式、客户端完整版本和报错。客户端能启动只说明安装成功，仍需要单独验证呆瓜接口。
