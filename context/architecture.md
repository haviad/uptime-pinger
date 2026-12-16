# Architecture Context

## Stack

| Layer    | Technology                   | Role                              |
| -------- | ---------------------------- | --------------------------------- |
| Backend  | Go 1.26, `net/http`          | API, SSE, worker pool             |
| Frontend | React 19 + TypeScript + Vite | Live table                        |
| Storage  | In-memory map with mutex     | Targets and last result           |
| Delivery | `go:embed` + Docker `scratch`| Single binary with the web build  |

## System Boundaries

- `cmd/pinger` — `main`: config from env, wiring, graceful shutdown.
- `internal/checker` — one HTTP check and the worker pool. Knows
  nothing about the API or SSE.
- `internal/store` — targets and last results. Thread-safe.
- `internal/hub` — fan-out of events to SSE subscribers.
- `internal/ratelimit` — token bucket (`Allow`, `Wait`).
- `internal/api` — HTTP handlers, middleware, SSE endpoint.
- `web/` — React app. `web/dist` is embedded into the binary.

## Data Flow

1. `POST /api/targets` adds a target to the store and sends it to
   the scheduler.
2. The scheduler sends targets to the `jobs` channel. Workers read
   `jobs`, wait for the outbound limiter, then check.
3. Workers write `Result` to the `results` channel.
4. One collector goroutine reads `results`, updates the store, and
   publishes to the hub.
5. The hub copies the event to each SSE subscriber channel.

## Storage Model

- **Memory**: targets and last result. Data is lost on restart.

## Auth and Access Model

- No auth. The service is for one trusted operator.
- The rate limiter keys on client IP.
- The dialer refuses private, loopback, and link-local IPs unless
  `ALLOW_PRIVATE=true`. This stops server-side request forgery.

## Invariants

1. Every check runs under a context with a timeout.
2. A slow SSE client never blocks the hub. The hub drops the event
   for that client when its buffer is full.
3. Only the collector goroutine writes results to the store.
4. All goroutines stop when the root context ends.
5. `internal/checker` has no import of `internal/api` or `internal/hub`.
