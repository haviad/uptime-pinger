# Progress Tracker

## Current Phase

Complete. Waiting for the human to commit and push.

## Current Goal

None.

## Completed

- Backend: ratelimit, checker and pool, store, hub, monitor, api, main.
  `go vet` and `go test -race ./...` pass (37 tests).
- Benchmark: 1,000 URLs in 6.46 s (8 workers) down to 0.22 s (256 workers).
- Frontend: live table, add form, theme toggle, empty/loading/error states.
- Dockerfile: `scratch` image, 9.96 MB. Run test passed (health, TLS check,
  private-address block).
- README with architecture, run steps, settings, benchmark.
- Browser click-through (antislop R-35): see the list below.

### Click-through record (Chrome, dev build served by the binary)

- Page load → table shows "Connecting", then the snapshot. No app console errors.
- Add `example.com` → row appears as pending, then Up with code and latency.
- Add `localhost:9` → Down row sorts first, shows the dial error.
- Add `ftp://x.com` → inline error "scheme ftp is not supported".
- Dark mode toggle → light theme applies, button text and `aria-pressed`
  change. Both themes checked by screenshot.
- Remove → row leaves the table without refresh.
- POST from another page context → row appears in an open tab (SSE).
- 375 px iframe → no horizontal overflow, rows become labeled blocks.

## In Progress

- None.

## Next Up

- Optional: persist targets (SQLite), alert hooks.

## Open Questions

- None.

## Architecture Decisions

- In-memory store. The task does not need persistence. Fewer parts.
- Own token bucket (about 40 lines). The standard library has no
  rate limiter, and the task asks for one.
- SSE through `net/http` only. No library.
- Private IPs blocked by default, because users give URLs that the
  server fetches.
- Benchmark stops at 256 workers. The local test server resets
  connections at 512.

## Session Notes

- Never commit or push. Write the message for the human.
- Suggested commit message: `feat: uptime pinger with Go worker pool, SSE table, and scratch image`

## Redesign 2026-12-11

The frontend has a new look that follows sentry.io. See
`context/ui-context.md`. Type check, production build, and browser
interaction tests passed. Changes are not committed.
