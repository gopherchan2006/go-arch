# Chain of Responsibility (Go, stdlib)

Educational example: a chain of three handlers processes a `Request` (`Amount`, `Currency`, `UserTier`).

1. **ValidationHandler** — rejects `Amount <= 0` (stops chain, returns error).
2. **LimitHandler** — for `UserTier == "basic"`, rejects `Amount > 1000`.
3. **ApprovalHandler** — terminal success (`Approved: true`).

## Build & test

```bash
go test ./...
```

## Chain of Responsibility vs HTTP middleware

- **CoR**: each handler decides whether it **fully handles** the domain request or **forwards** to the next policy/handler. Often modeled as a linked list of domain rules; the “request” is a business struct, not `*http.Request`.
- **HTTP middleware**: wraps `http.Handler` for **cross-cutting transport** concerns (logging, headers, auth). The “next” is always another `http.Handler`; the contract is transport-level, not a sequence of business rules (though you can approximate CoR with middleware, the intent differs).

## Chain of Responsibility vs Decorator

- **CoR**: at most **one** handler in the chain handles a given case, or passes **along**; order encodes **which rule runs when**; handlers are peers in a pipeline of decisions.
- **Decorator**: wraps an object to **add behavior before/after** every call to the same underlying operation; typically **all** decorators in the stack run for each call, not “first match wins / pass to next policy”.

## API sketch

- `Handler` — `Handle(Request) (Result, error)` and `SetNext(Handler)`.
- `BuildDefaultChain()` — wires Validation → Limit → Approval.
