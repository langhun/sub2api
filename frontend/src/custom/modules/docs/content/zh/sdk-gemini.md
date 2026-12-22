<!-- beginner -->
## 先验证 Gemini 原生接口

用支持 Gemini 原生协议的分组创建 [API Key](/docs/api-keys)，按 [模型列表](/docs/models) 确认 `/v1beta/models` 返回的模型名称。Python 示例里的模型位置填 ID 部分。如果返回 `models/某个ID`，示例中填 `某个ID`。

安装 Python 后执行 `python -m pip install google-genai`。把下面代码保存为 `test_gemini.py`，改好模型后运行 `python test_gemini.py`。按提示输入呆瓜 Key。


```python
from getpass import getpass
from google import genai
from google.genai import types

client = genai.Client(
    api_key=getpass("DaiGua API key: "),
    http_options=types.HttpOptions(
        base_url="https://api.daigua.icu",
        api_version="v1beta",
    ),
)
response = client.models.generate_content(
    model="REPLACE_WITH_MODEL_ID",
    contents="Reply only OK",
)
print(response.text)
```

终端应打印回复。如果 SDK 报 404，确认 `base_url` 是站点根地址、`api_version` 为 `v1beta`。401 时核对 Key，模型错误时重新查原生列表。

## 想用 Gemini CLI

先跑通上面的测试，再看 [Gemini CLI 官方配置](https://github.com/google-gemini/gemini-cli)。记录 `gemini --version`，确认该版本支持 Gemini API Key 登录和自定义 Gemini API 地址。若当前版本只提供官方登录流程，使用上方已验证的 SDK 方式。

<!-- reference -->
## REST 对照

原生文本请求走 `POST /v1beta/models/{model}:generateContent`，使用 `x-goog-api-key`。请求体示例为 `{"contents":[{"role":"user","parts":[{"text":"Reply only OK"}]}]}`。回复在 `candidates[].content.parts[]`。流式路径请看 [流式响应](/docs/streaming)。
