<!-- beginner -->
## 把一小段文字转成向量

向量是一组数字，常用于搜索相似文本或制作知识库。先创建 [API Key](/docs/api-keys)，并确认分组和目标模型开放 Embeddings 能力。复制 [模型 ID](/docs/models)。在 macOS、Linux 或 Git Bash 将下面的示例 Key 和模型替换成自己的值，再运行命令。

```bash
curl -sS 'https://api.daigua.icu/v1/embeddings' \
  -H 'Authorization: Bearer sk-demo-replace-me' \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_EMBEDDING_MODEL_ID","input":"One sentence for a search index."}'
```

成功时 `data[0].embedding` 是一组数字。若接口或模型不可用，先确认同一把 Key 的分组确实开放了向量模型。若遇到输入限制，先发一小段文字验证。

<!-- reference -->
## 建索引和查询使用同一个模型

`POST /v1/embeddings` 用 `input` 接收文本，批量输入和维度参数以模型支持为准。检索时使用建索引时的模型和维度，否则向量无法直接比较。更换模型或维度后重建受影响的索引。
