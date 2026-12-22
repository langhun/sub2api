<!-- beginner -->
## Turn one sentence into a vector

A vector is a list of numbers used for tasks such as text similarity or knowledge-base search. Create an [API key](/docs/api-keys) in a group that supports embeddings and copy the [embedding model ID](/docs/models). On macOS, Linux, or Git Bash, replace the example key and model and run:

```bash
curl -sS 'https://api.daigua.icu/v1/embeddings' \
  -H 'Authorization: Bearer sk-demo-replace-me' \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_EMBEDDING_MODEL_ID","input":"One sentence for a search index."}'
```

Look for a numeric array in `data[0].embedding`. If the endpoint or model is unavailable, check whether the key's group supports an embedding model. If the request exceeds an input limit, test with one short sentence.

<!-- reference -->
## Use the same model for indexing and search

`POST /v1/embeddings` takes text in `input`. Check model support before using arrays or the optional dimensions parameter. Use the same model and dimensions for indexing and querying. Rebuild the affected index when switching the model or dimensions.
