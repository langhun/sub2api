<!-- beginner -->
## 1. Open Batch Images

Sign in, open [Batch Images](/batch-image), and click **Create Batch Job**. You need an active Gemini [API key](/docs/api-keys) in a group that enables batch image generation. The model list updates for the selected key.

## 2. Try one prompt first

Choose the key, model, and an image size supported by that model. The task name is optional. Enter a short prompt such as “A red mug on a white desk.” Attach a reference image only if needed. Add the prompt to the list, check that it appears, set the output count to one, and submit.

![DaiGua’s batch job creation form](asset:site/batch-create.png "Actual Create Batch Job form in a local DaiGua test instance")

## 3. Check and download the result

The job list shows queue and processing status. Open the job by name and load previews as needed. Once images succeed, download the ZIP. If some prompts fail, use **More → Retry Failed Items** on that job.

## Common issues

- **No key or model appears.** Check that the key is active and belongs to an eligible Gemini group.
- **The form cannot be submitted.** Check that the prompt was added to the list and the size and reference images are supported. Read the limits shown on the form.
- **The ZIP is too large or the job is still queued.** Wait for a status update. Download fewer jobs per request when the ZIP is too large.

<!-- reference -->
## Batch Image API

Use Bearer authentication with an eligible key. Use the same key to check, download, or cancel the job.

| Action | HTTP request |
| --- | --- |
| List available models | `GET /v1/images/batches/models` |
| Submit | `POST /v1/images/batches` |
| Check status and items | `GET /v1/images/batches/{id}`, `GET /v1/images/batches/{id}/items` |
| Download | `GET /v1/images/batches/{id}/download` |
| Cancel | `POST /v1/images/batches/{id}/cancel` |

Use a unique `custom_id` per item. Total images are the sum of all `output_count` values. Check model size support and current limits before submitting. Billing is based on successful outputs, including images completed before cancellation. For automation, the **Usage Guide** in Batch Images offers copyable API instructions.
