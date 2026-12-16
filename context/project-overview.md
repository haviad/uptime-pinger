# Uptime Pinger

## Overview

Uptime Pinger checks if web URLs respond. A user adds URLs in a web
page. A pool of goroutines checks all URLs at the same time. Each
result goes to the browser as a live table row over Server-Sent
Events (SSE). The project is a Go portfolio piece. It shows
concurrency (worker pool, channels, context timeouts), rate limiting,
and a single-binary Docker image.

## Goals

1. Check 1,000 URLs in a few seconds on one machine. The README
   shows the measured time.
2. Show every result in the browser without a page refresh.
3. Ship one static binary that serves the API and the web page.

## Core User Flow

1. User opens the page.
2. User types a URL and presses "Add URL".
3. The row appears with status "pending".
4. A worker checks the URL. The row changes to "up" or "down" with
   status code and latency.
5. The scheduler checks all URLs again on each interval.
6. User removes a URL when it is not needed.

## Features

### Checking

- Worker pool with N workers (default 32).
- Per-check timeout through `context.WithTimeout`.
- Scheduled re-check on an interval (default 30 s).
- Check on add.

### Live updates

- `GET /api/events` streams SSE: `snapshot`, `result`, `removed`.
- Browser reconnects by itself (`EventSource`).

### Protection

- Per-client token-bucket rate limiter on write endpoints.
- Global outbound limiter caps checks per second.
- Private and loopback addresses are blocked by default.

## Scope

### In Scope

- In-memory store.
- REST API: add, list, remove URLs.
- React + TypeScript page with live table.
- Go tests, benchmark, Dockerfile.

### Out of Scope

- Accounts and login.
- Persistent storage across restarts.
- Alerts (email, chat).
- Check history charts.

## Success Criteria

1. `go test ./...` passes with `-race`.
2. A user adds a URL and sees the result in the table without refresh.
3. The Docker image runs as one binary with no runtime packages.
4. The README lists a measured time for 1,000 URLs.
