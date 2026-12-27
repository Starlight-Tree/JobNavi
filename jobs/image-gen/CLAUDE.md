# jobs/image-gen/ (image generation Cloud Run Job)

Repo-wide rules: root [CLAUDE.md](../../CLAUDE.md).

The ledger [docs/image-gen-resources.md](../../docs/image-gen-resources.md) is canonical for the deployed job (job name, location, image digest, model, successful runs).

- The code here is not necessarily the source of the deployed image (ledger §4). Never overwrite the existing job with this code (`6c01342` rewritten for R2).
- After a deploy, a model change or a storage change, the work is complete only once the ledger is updated.

## What it does

- Files: `main.py`, `Dockerfile`, `test_main.py`.
- With Vertex AI (`google-genai`), it generates one image from the row for its own task index (`document_id` `prompt` `aspect_ratio`) in an approved plan (environment variable `PLAN_JSON`).
- It writes the image to a Cloudflare R2 bucket (S3-compatible API, `boto3`; environment variable `R2_BUCKET`, reported as moved to the dedicated `docunavi-hero`: ledger 3.4) at `docunavi-hero/<document ID>/<first 16 chars of the plan hash>.png`. R2 is the official storage; GCS is not used.
- The plan is the plan.json made by docunavi's `plan` (docunavi's `docs/image-generation-design.md`).
- Environment variables: `GOOGLE_CLOUD_PROJECT`, `GOOGLE_CLOUD_LOCATION` (default `global`), `CLOUD_RUN_TASK_INDEX` (optional).
- Required: `PLAN_JSON`, `PLAN_SHA256` (SHA-256 of the UTF-8 bytes of `PLAN_JSON`), `R2_BUCKET`, `R2_ACCOUNT_ID` (32 hex digits), `R2_TEMP_CREDENTIALS` (JSON: `access_key_id` `secret_access_key` `session_token` `expires_at`; made by `scripts/issue-r2-temp-credentials.py`; with under 5 minutes left the job stops before generating).
- `requirements.txt` pins `google-genai==2.30.1` and `boto3==1.40.76` (not verified against the real model or real R2).
- Nothing in the backend or frontend references this code.

## Rules

- Running it is billed. Do not run it. If it must run, show the prompt, the number of images, the number of runs and the estimated cost, and get approval.
- Give the job only a temporary key (15 to 30 minutes) that allows just `PutObject` and `HeadObject` and is limited to `docunavi-hero/`. Never pass the parent token. The code calls only `put_object` and `head_object` (never delete or list).
- Check with `head_object` first; if the object exists, finish without generating (exit code 0). Write with `If-None-Match: *` (a 412 means "already saved, not overwritten": exit code 0). Never overwrite an existing object.
- The extension is always `.png`. Only `Content-Type` is decided from the image bytes (PNG / JPEG / WebP). If the type cannot be determined, do not save.
- Log only the key and the byte count. Never log signed URLs, keys or tokens. Neither the key nor the URL is stored in the DB (docunavi's decision).
- Never write to another bucket or prefix (such as the existing job-site images). `OUTPUT_PREFIX` is a constant in the code, never an environment variable.
- The plan check stops the job before any API call when: `PLAN_SHA256` differs from the SHA-256 of `PLAN_JSON`; the task index is outside the plan; there are more than 20 items or more than `max_images`; the input is invalid (`document_id` digits only, `prompt` at most 1000 characters, `aspect_ratio` one of 1:1 / 16:9 / 4:3 / 3:2). Zero images gives exit code 1.

## Running tests

- `pip install -r requirements.txt pytest`, then `python -m pytest` in this folder. Not in CI.
- `test_main.py` uses a fake S3 and a fake genai: no real API, no real R2, no network. With a real boto3 client it stops each request just before sending and checks the endpoint, region `auto`, `If-None-Match: *`, the session token and the absence of extra checksum headers.

## Unverified

- Checked against real R2 (operator reports), including the new bucket `docunavi-hero` (a save line in a run log; retrieval and a visual check not done): ledger 3.2, 3.3, 3.4, 3.5.
- Not recorded in the ledger for this code: a check against real R2 of the 412 response (writing to an existing object) and of the `when_required` checksum setting.
- This code reads as deployed (report), but whether the deployed image is identical to it is unverified until `/app/main.py` inside the image is read (ledger §4).
- The size limit of the `PLAN_JSON` environment variable is unverified (a one-item plan is small).

## On hold

Do not change these now. To change one, propose an approach and get approval first.

- The Python version (`Dockerfile`: 3.11; `.python-version`: 3.13).
- The model name (`gemini-3.1-flash-lite-image`; `frontend/scripts/generate-images/` uses `gemini-nano-banana-2.1` over a different route, a Gemini API key + Batch).
- The default project ID written in the code. Project IDs can fall under the sensitive-terms check (`scripts/check-sensitive-terms.sh`).
