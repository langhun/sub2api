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

Gemini CLI 0.74.1 已用本地呆瓜验证。运行 `gemini --version` 确认版本，选择 **Gemini API Key** 方式，在启动客户端的终端设置 `GEMINI_API_KEY` 为呆瓜密钥，`GOOGLE_GEMINI_BASE_URL` 为 `https://api.daigua.icu`。地址填站点根地址，由客户端拼接 `/v1beta`。

在自己创建的测试文件夹中运行 `gemini -m REPLACE_WITH_MODEL_ID -p "Reply only OK"`。若客户端要求信任工作区，仅确认自己创建并了解内容的目录。模型 ID 以该 Key 的原生模型列表为准。[Gemini CLI 官方配置](https://geminicli.com/docs/reference/configuration/)

![Gemini CLI 使用自定义根地址并收到回复](asset:verified-clients/gemini-cli.png "Gemini CLI 0.74.1 · 实际运行界面（本地测试）")

<!-- reference -->
## REST 对照

原生文本请求走 `POST /v1beta/models/{model}:generateContent`，使用 `x-goog-api-key`。请求体示例为 `{"contents":[{"role":"user","parts":[{"text":"Reply only OK"}]}]}`。回复在 `candidates[].content.parts[]`。流式路径请看 [流式响应](/docs/streaming)。
