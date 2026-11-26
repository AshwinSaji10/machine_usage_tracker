# Machine and Equipment usage tracker

## Run the backend

From the repository root, start the server with hot reload:

```sh
cd server
air -c .air.toml
```

To run directly, use `go run ./cmd/server` from the same directory.
To provision an operator, run `go run ./cmd/server setup-operator EMAIL "DISPLAY NAME"`.

# to run the frontend app
npm run dev
