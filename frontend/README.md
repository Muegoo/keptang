# Keptang Frontend (SvelteKit)

This SvelteKit app is the primary UI for Keptang (`frontend/`). Currently it keeps transactions, accounts, and goals as synthetic sample data, marked by a persistent “ข้อมูลตัวอย่าง” badge, and is not yet wired to the Go finance API, LINE login, or a database. Changes to sample finances and slip settings stay in page memory and reset when the page reloads; the light/dark theme can persist locally.

The add-entry dialog can send up to 30 JPEG, PNG, or WebP slips (10 MiB each) to the local OCR helper. Results can be reviewed and saved only as sample transactions in browser memory. The helper binds to loopback and requires the PaddleOCR service at `127.0.0.1:8866`; the UI remains disconnected from the real finance API or database for now.

## Development

- Node.js 22.17 or newer is required by the pinned dependencies; Node.js 24 LTS is recommended.
- `npm install`
- `npm run dev`
- `npm run check`
- `npm test`
- `npm run build`

To use slip reading, start PaddleOCR at `http://127.0.0.1:8866`, start the helper from the `backend` module with `go run ./cmd/slip-preview`, and serve this prototype at the helper's allowed origin with `npm run dev -- --host 127.0.0.1 --port 5174 --strictPort`. The helper source and request contract are documented in [backend/internal/slippreview/server.go](../backend/internal/slippreview/server.go).

The static SPA build uses `index.html` as its fallback. Configure the static host to serve that file for direct visits and reloads on deep routes such as `/summary` and `/settings`.

## Design system

See [DESIGN.md](./DESIGN.md) for the implemented visual system and `.impeccable/design.json` for component examples and design extensions.
