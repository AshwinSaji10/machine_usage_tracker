# Machine and Equipment usage tracker

## Run the backend

From the repository root, start the server with hot reload:

```sh
cd server
air -c .air.toml
```

To run directly, use `go run ./cmd/server` from the same directory.
To provision an operator, run `go run ./cmd/server setup-operator EMAIL "DISPLAY NAME"`.

For the two-hospital demo, run `go run ./cmd/server setup-hospitals` from `server/` while MongoDB is local and no Sunrise runs are active. This command consolidates the old Sunrise locations, adds KIMS, and prints the paths to the migration backup and new demo credentials when it creates them. Keep the credentials file private. Rerunning setup preserves existing passwords and approvals.

Use the Sunrise or KIMS operator and supervisor sign-ins to test site isolation. The company-wide billing admin can open **Billing → Machines** to see both fleets. To issue a sample statement, select either client and use a range covering 29 November 2026. The confirmed demo data includes an approved and a pending run for each client.

To rename existing local demo catalog labels (old `SC-001` / `SCTEST-*` / `Site A` style names) to the current believable demo set, run:

```sh
cd server
go run ./cmd/relabel-demo
```

## Operator QR labels

Printed machine QR codes encode **only** the machine’s unique `asset_code` as plain text (for example `SCB-014`). Do not put Mongo IDs, rates, client, or site data in the sticker.

`setup-operator` seeds sample machines and prints their QR payloads (typically `SCB-014`, `VAC-027`) under Sunrise Multispeciality Hospital. The operator app resolves the code against its assigned catalog (or `GET /api/operator/machines/by-code`), then starts a session with the machine ID after slide-to-start. Floor and wing changes inside a facility do not require a transfer.

Sample PNG stickers for camera or **Choose QR image** testing live in [`test_files/`](test_files/). Use a file whose payload matches an asset code in **Choose from list** for the signed-in operator. Older `SCTEST-*.png` payloads are stale after relabel — regenerate stickers for `SCB-014` / `VAC-027`, or pick machines from the list.

## Switch the Netlify backend

Set `TRACKER_BACKEND` as a build environment variable in Netlify, then redeploy the site to apply it.

| `TRACKER_BACKEND` | API and database |
| --- | --- |
| `render` or unset | Render runs the Go API and reads `MONGODB_URI` and `MONGODB_DATABASE` from its own environment. |
| `ngrok` | Netlify sends API requests through ngrok to your local Go server. Use the local MongoDB settings below. |

For `ngrok`, start local MongoDB, then run the Go server from the repository root in PowerShell:

```powershell
cd server
$env:MONGODB_URI = 'mongodb://127.0.0.1:27017'
$env:MONGODB_DATABASE = 'collection_manager'
$env:LISTEN_ADDR = '127.0.0.1:8080'
go run ./cmd/server
```

Run `ngrok http 8080` in a second terminal. The ngrok profile defaults to the tunnel previously used by this repo. If ngrok shows a different forwarding URL, set `NGROK_BACKEND_URL` in Netlify to that HTTPS origin and redeploy. Keep the Atlas credentials in Render's environment. Local MongoDB and Atlas hold independent data.

# to run the frontend app
npm run dev
