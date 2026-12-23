<!-- beginner -->
## Make a regular request first

Start with a working [Chat](/docs/chat-completions), [Messages](/docs/messages), or [Responses](/docs/sdk-openai) request. Streaming displays parts of a reply while the model is writing. If your client offers a streaming switch, turn it on and repeat the same prompt.

On macOS, Linux, or Git Bash, inspect the raw stream with your verified key and model:

```bash
curl -NsS 'https://api.daigua.icu/v1/chat/completions' \
  -H 'Authorization: Bearer sk-demo-replace-me' \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_MODEL_ID","messages":[{"role":"user","content":"Say hello in one sentence."}],"stream":true}'
```

Look for successive `data:` events. If the regular request works but streamed text arrives together, compare the client with `curl -N` and check buffering in any proxy you operate. If a stream stops early, record the last event, time, and request ID.

<!-- reference -->
## Event formats

| Protocol | Text and completion |
| --- | --- |
| Chat Completions | Read `choices[].delta.content` and handle `[DONE]` |
| Responses | Handle `response.output_text.delta` and watch for completion or failure events |
| Anthropic Messages | Read `content_block_delta` and confirm `message_stop` |
| Native Gemini | Use the `:streamGenerateContent?alt=sse` model path and read candidate content |

HTTP 200 can arrive before the response is complete. Read the events through the final status.
