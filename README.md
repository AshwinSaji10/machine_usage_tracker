# Machine and Equipment usage tracker

## Run the backend

From the repository root, start the server with hot reload:

```sh
cd server
air -c .air.toml
```

To run directly, use `go run ./cmd/server` from the same directory.
To provision an operator, run `go run ./cmd/server setup-operator EMAIL "DISPLAY NAME"`.

## Operator QR labels

Printed machine QR codes encode **only** the machine’s unique `asset_code` as plain text (for example `SC-001`). Do not put Mongo IDs, rates, client, or site data in the sticker.

`setup-operator` seeds sample machines and prints their QR payloads (typically `SC-001`, `VC-002`). The operator app scans that text, resolves it against the assigned machine catalog (or `GET /api/operator/machines/by-code`), then starts a session with the machine’s id after slide-to-start.

Sample PNG stickers for camera or **Choose QR image** testing live in [`test_files/`](test_files/). Use a file whose payload matches an asset code in **Choose from list** for the signed-in operator.

# to run the frontend app
npm run dev
