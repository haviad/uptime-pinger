# Code Standards

## General

- Keep each package small and single-purpose.
- Use the standard library first. Add a dependency only when the
  standard library cannot do the job.
- Fix root causes. Do not add workarounds.

## Go

- Run `gofmt` and `go vet` before each unit is done.
- Pass `context.Context` as the first argument of blocking functions.
- Return errors. Wrap with `%w`. Do not panic in library code.
- Every goroutine has a clear owner and a clear stop condition.
- Run tests with `-race`.
- Write table-driven tests.

## TypeScript

- Strict mode is on.
- Do not use `any`. Use explicit interfaces.
- Parse SSE payloads at the boundary before use.

## Styling

- Use CSS custom properties from `ui-context.md`. No hex values
  in component rules.
- Use plain CSS in `src/styles.css`. No CSS framework.

## API

- Validate input before any logic.
- Return JSON for success and errors: `{"error":"message"}`.
- Limit request body size.

## File Organization

- `cmd/pinger/` — entry point.
- `internal/<pkg>/` — one package per boundary.
- `web/src/` — React source. One component per file.
- `web/dist/` — build output. Git ignores it except `.gitkeep`.
