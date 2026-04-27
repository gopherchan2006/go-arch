# Hub Pattern with Stubs (Go)

This example shows an architecturally separated `Hub` pattern implementation
that uses stub clients instead of WebSocket connections.

## Structure

- `cmd/demo/main.go` - entry point.
- `internal/app/demo.go` - application scenario (use case).
- `internal/hub/hub.go` - central coordinator and message routing.
- `internal/client/stub_client.go` - stub client (console consumer).
- `internal/domain/message.go` - message domain model.

## Responsibility Separation Principles

- Hub does not know how a client actually reads/writes data.
- A client does not know Hub internal state.
- The domain model is separated from infrastructure logic.
- Startup flow is isolated in `app`, so `main` stays minimal.

## Run

From the `hub-stub-example` folder:

```bash
go run ./cmd/demo
```
