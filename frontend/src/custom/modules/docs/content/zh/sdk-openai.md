<!-- beginner -->
## 用 Python 发送 Responses 请求

准备 Python 和 [API Key](/docs/api-keys)，并用同一把 Key 确认 [模型 ID](/docs/models) 及 Responses 能力。以下示例在终端中运行，Windows 和 macOS/Linux 都可使用。Python 命令在你的系统上也可能叫 `py` 或 `python3`。

1. 在终端执行 `python -m pip install openai`。
2. 新建 `test_daigua.py`，复制下方代码。把 `REPLACE_WITH_MODEL_ID` 换成真实 ID。
3. 在文件所在目录执行 `python test_daigua.py`，按提示粘贴站内 Key。输入内容会隐藏。


```python
from getpass import getpass
from openai import OpenAI

client = OpenAI(
    api_key=getpass("DaiGua API key: "),
    base_url="https://api.daigua.icu/v1",
)
response = client.responses.create(
    model="REPLACE_WITH_MODEL_ID",
    input="Reply only OK",
)
print(response.output_text)
```

终端打印模型回复即为成功。如果客户端只支持 Chat，使用 [Chat Completions](/docs/chat-completions)。配置 Codex 时打开 [编程客户端指南](/docs/grok-cli)。

## 报错从哪里查

401 时确认粘贴的是站内 Key。404 时检查 `base_url` 是否以单个 `/v1` 结尾，以及客户端是否走了 `/v1/responses`。出现模型或参数错误时用 [最小请求](/docs/troubleshooting) 对照。

<!-- reference -->
## Node.js SDK

先在项目目录执行 `npm install openai`，设置环境变量 `DAIGUA_API_KEY`，把下面代码保存为 `test-daigua.mjs`，替换模型后执行 `node test-daigua.mjs`。


```javascript
import OpenAI from 'openai'

const client = new OpenAI({
  apiKey: process.env.DAIGUA_API_KEY,
  baseURL: 'https://api.daigua.icu/v1',
})
const response = await client.responses.create({
  model: 'REPLACE_WITH_MODEL_ID',
  input: 'Reply only OK',
})
console.log(response.output_text)
```

Responses 用 `input`，Chat 用 `messages`。根据软件和分组支持选择协议。
