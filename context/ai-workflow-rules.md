# AI Workflow Rules

## Approach

Build in small units. Each unit works end to end before the next
unit starts. Use the context files as the spec. Do not invent
behavior that the files do not define.

## Scoping Rules

- Work on one unit at a time.
- Prefer small, verifiable changes.
- Do not mix backend and frontend work in one step.

## Units, in order

1. `ratelimit` package and tests.
2. `checker` package (single check, worker pool) and tests.
3. `store` and `hub` packages and tests.
4. `api` package and tests.
5. `cmd/pinger` wiring.
6. Frontend.
7. Dockerfile, benchmark, README.

## Handling Missing Requirements

- Do not invent product behavior.
- Add an open question to `progress-tracker.md` before continuing.

## Protected Files

- `web/dist/.gitkeep` — keeps `go:embed` valid before the first build.

## Keeping Docs in Sync

Update the context files when architecture, scope, or standards
change.

## Before Moving to the Next Unit

1. The unit works end to end.
2. No invariant in `architecture.md` is broken.
3. `go vet ./...` and `go test -race ./...` pass.
4. `progress-tracker.md` is current.
5. For UI units: the antislop Delivery Gate passes.
6. Never commit or push. Write the commit message only.
