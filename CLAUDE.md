# eval-forge

## Build & Test
- Build: make build
- Test: make test
- Language: Go

## Instructions
- Read SPEC.md for full requirements
- Implement all functionality described in SPEC.md
- Write real tests that pass
- Run make test before finishing

## Architecture

The module is `github.com/timholm/eval-forge`. Code is organized into two internal packages:

- `internal/stats` — pure statistical functions with no dependencies outside stdlib. Entry points: `PassAtKFromTrials`, `CompareRuns`, `BootstrapPassAtKCI`, `MinSampleSize`, `IQM`.
- `internal/storage` — SQLite persistence via `modernc.org/sqlite`. Entry point: `storage.Open(path)` returns a `*Store`. Schema migrations run automatically on open.

Data flow: a `Run` contains many `Task`s; each `Task` has many `Trial`s (one per attempt). `RunSummaryFor` aggregates trials into pass@1/5/10 and IQM score.

## Patterns

- **Error handling**: functions return `(value, error)`; sentinel `stats.ErrInvalidInput` for bad arguments.
- **Naming**: exported types are nouns (`StatResult`, `VerdictResult`, `PowerAnalysis`); exported functions are verbs or `<Noun>For` (`CompareRuns`, `RunSummaryFor`).
- **Tests**: table-driven tests in `_test.go` files alongside source. Use `t.Errorf` not `t.Fatalf` unless the test cannot continue.
- **No global state**: `Bootstrap` accepts an explicit `*rand.Rand`; pass `nil` to get a deterministic default seed (42).

## Common Tasks

- Add a new metric: add a function to `internal/stats/passatk.go` or a new file in `internal/stats/`
- Add a new storage query: add a method on `*Store` in `internal/storage/sqlite.go`
- Add a new data model: add a struct to `internal/storage/models.go`
- Fix a stats bug: check `internal/stats/`; run `go test ./internal/stats/...`
- Run tests: make test
