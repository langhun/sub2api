<!-- beginner -->
## 先让普通请求成功

选一个已经能返回文本的 [Chat 请求](/docs/chat-completions)、[Messages 请求](/docs/messages) 或 [Responses 请求](/docs/sdk-openai)。聊天软件中的「流式输出」会在模型还在写时把生成内容逐步显示出来。客户端支持时，打开开关再用同一句话测试。

下面演示在 macOS、Linux 或 Git Bash 中查看原始流。把 Key 和模型换成刚验证过的值。

```bash
curl -NsS 'https://api.daigua.icu/v1/chat/completions' \
  -H 'Authorization: Bearer sk-demo-replace-me' \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_MODEL_ID","messages":[{"role":"user","content":"Say hello in one sentence."}],"stream":true}'
```

正常时终端逐步显示 `data:` 开头的事件。若普通调用能用、流却迟迟不显示，先用 `curl -N` 对照客户端。自己的反代或代理也可能缓冲流。遇到中断，记录最后一个事件以及时间和请求 ID。

<!-- reference -->
## 对应协议的事件格式

| 协议 | 文本与完成标志 |
| --- | --- |
| Chat Completions | 从 `choices[].delta.content` 取增量，识别 `[DONE]` |
| Responses | 处理 `response.output_text.delta`，按完成或失败事件收尾 |
| Anthropic Messages | 读取 `content_block_delta`，用 `message_stop` 确认完成 |
| Gemini 原生流 | 使用模型 `:streamGenerateContent?alt=sse` 路径，按返回的候选内容处理 |

看到 HTTP 200 只代表流已开始。完整消费事件并检查最终状态。
