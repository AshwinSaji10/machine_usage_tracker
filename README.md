# Machine and Equipment usage tracker

## Run the backend

From the repository root, start the server with hot reload:

```sh
cd server
air -c .air.toml
```

To run directly, use `go run ./cmd/server` from the same directory.
To provision an operator, run `go run ./cmd/server setup-operator EMAIL "DISPLAY NAME"`.

To rename existing local demo catalog labels (old `SC-001` / `SCTEST-*` / `Site A` style names) to the current believable demo set, run:

```sh
cd server
go run ./cmd/relabel-demo
```

## Operator QR labels

Printed machine QR codes encode **only** the machine’s unique `asset_code` as plain text (for example `SCB-014`). Do not put Mongo IDs, rates, client, or site data in the sticker.

`setup-operator` seeds sample machines and prints their QR payloads (typically `SCB-014`, `VAC-027`) under Sunrise Multispeciality Hospital / Main Block – Ground and Level 1. The operator app scans that text, resolves it against the assigned machine catalog (or `GET /api/operator/machines/by-code`), then starts a session with the machine’s id after slide-to-start.

Sample PNG stickers for camera or **Choose QR image** testing live in [`test_files/`](test_files/). Use a file whose payload matches an asset code in **Choose from list** for the signed-in operator. Older `SCTEST-*.png` payloads are stale after relabel — regenerate stickers for `SCB-014` / `VAC-027`, or pick machines from the list.

# to run the frontend app
npm run dev
