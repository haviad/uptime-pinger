# Uptime Pinger

Add URLs. A pool of goroutines checks them at the same time. Each result
appears in a live table in the browser, with no page refresh.

The backend is Go (`net/http`, no web framework). The frontend is React and
TypeScript. The Docker image holds one static binary, about 10 MB.

## The problem

Checking many URLs one after another is slow. With a 50 ms response time,
1,000 checks take 50 seconds. A worker pool runs many checks at once, but
it needs limits: a timeout for each check, a cap on checks per second, and
a guard so the server does not fetch private addresses for a user.

## Architecture

```text
browser ── POST /api/targets ──▶ api ──▶ store (map + mutex)
   ▲                              │
   │                              └─ Check(target) ─▶ pool.jobs (channel)
   │                                                      │
   │                                       N workers: limiter.Wait → HTTP GET
   │                                       under context.WithTimeout
   │                                                      │
   └── GET /api/events (SSE) ◀── hub ◀── collector ◀── pool.results (channel)
                                           (one goroutine, only writer to store)
```

| Package             | Job                                                      |
| ------------------- | -------------------------------------------------------- |
| `internal/checker`  | One HTTP check and the worker pool. No other imports.    |
| `internal/store`    | Targets and last result, in memory.                      |
| `internal/hub`      | Copies each event to every SSE subscriber.               |
| `internal/monitor`  | Schedules re-checks and moves results from pool to hub.  |
| `internal/ratelimit`| Token bucket, and one bucket per client IP.              |
| `internal/api`      | JSON endpoints, SSE endpoint, static files.              |
| `web/`              | React app. The build is embedded with `go:embed`.        |

Design rules:

- Every check runs under `context.WithTimeout`.
- A slow SSE client never blocks the hub. The hub drops the event for that
  client when its buffer is full. The next result for the same URL repairs
  the table, because each event carries the full target.
- The dialer refuses loopback, private, and link-local addresses after DNS
  resolution. This stops server-side request forgery. Set
  `ALLOW_PRIVATE=true` to turn it off.
- Two rate limiters:
  - Writes (`POST`, `DELETE`): a token bucket for each client IP.
  - Outbound checks: one global bucket (`MAX_CHECKS_PER_SEC`).
- The server ignores `X-Forwarded-For`, because any client can forge it.
  Behind a reverse proxy, all clients share the proxy IP.

## Run it

With Docker:

```bash
docker build -t uptime-pinger .
docker run --rm -p 8080:8080 uptime-pinger
```

Open <http://localhost:8080>.

Without Docker (Go 1.26, Node 24, pnpm):

```bash
cd web && pnpm install && pnpm build && cd ..
go run ./cmd/pinger
```

For frontend work, run `go run ./cmd/pinger` and `pnpm dev` in `web/`. Vite
proxies `/api` to port 8080.

### Settings

| Variable             | Default | Meaning                                       |
| -------------------- | ------- | --------------------------------------------- |
| `PORT`               | `8080`  | Listen port.                                  |
| `WORKERS`            | `32`    | Goroutines in the pool.                       |
| `CHECK_TIMEOUT`      | `5s`    | Deadline for each check.                      |
| `CHECK_INTERVAL`     | `30s`   | Time between re-checks of all URLs.           |
| `MAX_TARGETS`        | `2000`  | Most URLs the list can hold.                  |
| `MAX_CHECKS_PER_SEC` | `200`   | Global cap on checks. `0` means no cap.       |
| `WRITE_RATE_PER_SEC` | `2`     | Add/remove requests for each client IP.       |
| `WRITE_BURST`        | `10`    | Burst size for the write limiter.             |
| `ALLOW_PRIVATE`      | `false` | Allow checks of private addresses.            |

### API

| Method and path           | Result                                       |
| ------------------------- | -------------------------------------------- |
| `GET /api/targets`        | List of targets.                             |
| `POST /api/targets`       | Body `{"url":"example.com"}`. Returns `201`. |
| `DELETE /api/targets/:id` | Returns `204`.                               |
| `GET /api/events`         | SSE: `snapshot`, `result`, `removed`.        |
| `GET /healthz`            | `ok`.                                        |

Errors return `{"error":"message"}` with `400`, `404`, `409` (duplicate),
`429` (rate limit), or `507` (list full).

## Tests

```bash
go vet ./...
go test -race ./...
```

The tests cover the token bucket (with a fake clock), the checker (up, down,
redirect, timeout, cancel, private-address block), the pool (concurrency
limit, limiter use, cancel), the store, the hub (slow subscriber), the
monitor, and the API (validation, rate limit, SSE stream).

## Benchmark

How long does it take to check 1,000 URLs?

```bash
go test ./internal/checker -run '^$' -bench CheckAll1000 -benchtime 3x
```

The benchmark checks 1,000 different URLs on a local server. The server
answers after 50 ms, to stand in for a remote site. The numbers show the
cost of the pool and the HTTP client. They do not show real network
conditions.

Measured on an Apple M3, Go 1.26.5, 3 runs each (8 workers: 1 run):

| Workers | Time for 1,000 URLs | Checks per second |
| ------: | ------------------: | ----------------: |
|       8 |              6.46 s |               155 |
|      32 |              1.66 s |               604 |
|     128 |              0.42 s |             2,359 |
|     256 |              0.22 s |             4,545 |

One worker would need about 50 s. The time follows `1000 × 50 ms ÷ workers`,
so the pool adds little overhead. With 512 workers the local test server
reset some connections, so the benchmark stops at 256. The default
`MAX_CHECKS_PER_SEC=200` caps a real deployment below these numbers on
purpose.

## Limits

- The store is in memory. A restart clears the list.
- There is no login. Run it for one trusted operator.
- A check is one `GET` and reports the time to response headers.
