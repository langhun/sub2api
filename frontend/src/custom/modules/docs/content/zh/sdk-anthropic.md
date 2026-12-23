<!-- beginner -->
## 先用 SDK 验证 Messages

用支持 Messages 的分组创建 [API Key](/docs/api-keys)，找一个 [模型 ID](/docs/models)，并安装 Python。运行 `python -m pip install anthropic`。把下面代码保存为 `test_messages.py`，改好模型 ID，然后运行 `python test_messages.py`。在隐藏输入提示中粘贴呆瓜 Key。


```python
from getpass import getpass
from anthropic import Anthropic

client = Anthropic(
    api_key=getpass("DaiGua API key: "),
    base_url="https://api.daigua.icu",
)
response = client.messages.create(
    model="REPLACE_WITH_MODEL_ID",
    max_tokens=64,
    messages=[{"role": "user", "content": "Reply only OK"}],
)
for block in response.content:
    if block.type == "text":
        print(block.text)
```

输出助手文本即为成功。若失败，先用 [Messages 原始请求](/docs/messages) 确认地址、Key 和模型。

## 再配置 Claude Code

1. 按 [官方安装说明](https://code.claude.com/docs/en/setup) 安装，运行 `claude --version`。
2. 在 [API 密钥](/keys) 点开 **使用密钥**，切到 Claude Code 和你的系统选项。按弹窗设置 `ANTHROPIC_BASE_URL`、`ANTHROPIC_AUTH_TOKEN` 和模型。站点根地址示例为 `https://api.daigua.icu`。
3. 在同一个终端启动 `claude`，用 `claude --model REPLACE_WITH_MODEL_ID -p "Reply only OK"` 测试。替换模型，留意客户端启动时显示的鉴权冲突提示。

![Claude Code 通过本地呆瓜 Messages 接口收到回复](asset:verified-clients/claude-code.png "Claude Code 2.1.354 · 实际运行界面（本地测试）")

<!-- reference -->
## 两种认证字段

Python 示例使用 `x-api-key`。Claude Code 的网关令牌使用 Bearer 认证。若终端已经设置了其他提供方的 `ANTHROPIC_API_KEY` 或 `ANTHROPIC_AUTH_TOKEN`，在本次会话中只保留该配置需要的凭据。详见 [官方网关说明](https://code.claude.com/docs/en/llm-gateway)。
