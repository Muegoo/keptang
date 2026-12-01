# Local slip OCR prototype

`go run ./cmd/slip-preview` from `backend/` starts a development-only OCR helper at `http://127.0.0.1:8867`. It calls the local PaddleOCR service at `http://127.0.0.1:8866` by default and only accepts browser requests from `http://127.0.0.1:5174`. A loopback mock with a base path can be selected for local testing with `--paddle-url http://localhost:<port>/paddle`. It does not use LINE authentication, write transactions, or persist uploaded files or OCR results.

The helper exposes `GET /health` and `POST /read`. The latter accepts one multipart file field named `file`, up to 10 MiB, in JPEG, PNG, or WebP format. Images are decoded before OCR and limited to 36 megapixels and 12,000 pixels per dimension. Only two OCR requests run concurrently; a third receives HTTP 429. The OCR call has a 90-second deadline.

Successful responses return recognized document fields, conservative sender and recipient roles, per-field confidence, and review reasons. `reference_trusted` is always false. Raw OCR lines, uploaded bytes, filenames, and Paddle response bodies are never returned. Role parsing currently supports explicit BBL `จาก`/`ไปที่` and Dime `จาก`/`ไปยัง` labels only; other issuers leave parties unresolved for manual review. This helper does not decide income/expense categories or save ledger data.

The `--paddle-url` command-line option is server-side configuration and must point to a loopback HTTP authority. Browser requests cannot choose the OCR service. Keep both services bound to loopback during local development.
