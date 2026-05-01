# In-memory event bus (pub/sub, fan-out)

Small educational example: `Publish(topic, msg)` fan-outs **copies** of `msg` to every subscriber on that topic. Each subscriber gets its own `chan []byte` and an `Unsubscribe` function.

Run tests:

```bash
go test ./...
```

## Fan-out vs fan-in

- **Fan-out**: one event → many independent consumers (this bus: one `Publish` → N channel sends).
- **Fan-in**: many sources → one consumer (e.g. `select` over multiple channels into a single handler).

## Races and closing channels

- In Go, **only the sender side that “owns” the channel should close it**. Closing while another goroutine still sends causes a panic.
- Here the **bus goroutine** is the only writer to each subscriber channel; subscribers only read. Unsubscribe or shutdown closes the channel from that same loop, so sends and closes are serialized.

## WebSocket broadcast and slow clients

In real WS hubs you usually **do not** tear down the whole broadcast mechanism because one client is slow. Typical options: per-client buffer, drop messages for that client, or disconnect **only** that client. This example uses a **small buffer** and **drops** a message if a subscriber is not reading (non-blocking send); production code might instead disconnect that subscriber or use a larger buffer policy.

## API

- `NewBus(ctx)` — cancel `ctx` for graceful shutdown (all subscriber channels closed).
- `Publish(topic, msg []byte)` — fan-out with copied bytes.
- `Subscribe(topic) (<-chan []byte, func())` — receive-only channel + `Unsubscribe` (idempotent via `sync.OnceFunc` pattern per subscription).
- `Close()` — cancels internal context and waits until the bus loop exits.
