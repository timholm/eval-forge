# eval-forge

## Overview

eval-forge is a Go library for statistically rigorous agentic AI evaluation. It provides the statistical engine (pass@k, confidence intervals, power analysis, bootstrap resampling) and SQLite-backed storage needed to determine whether benchmark improvements are real or noise. It targets AI labs and engineering teams who run repeated eval trials and need authoritative verdicts before shipping.

## Quick Start

```
make build
make test
```

There is no standalone binary entry point yet — the project currently exposes a Go library API via `internal/stats` and `internal/storage`.

## Key Files

| File | Description |
|------|-------------|
| `internal/stats/passatk.go` | `PassAtK`, `PassAtKFromTrials`, `PassKCoverage`, `IQM` |
| `internal/stats/confidence.go` | `WilsonCI`, `ProportionCI`, `MeanCI`, `PassAtKCI`, `StatResult` |
| `internal/stats/bootstrap.go` | `Bootstrap`, `BootstrapCI`, `BootstrapMeanCI`, `BootstrapPassAtKCI` |
| `internal/stats/power.go` | `MinSampleSize`, `ComputePower`, `ZTestTwoProportions`, `CompareRuns`, `VerdictResult` |
| `internal/storage/models.go` | `Run`, `Task`, `Trial`, `RunSummary` structs |
| `internal/storage/sqlite.go` | `Store` with `Open`, `CreateRun`, `CreateTask`, `CreateTrial`, `RunSummaryFor` |
| `go.mod` | Module `github.com/timholm/eval-forge`, Go 1.22 |
| `Makefile` | `make build` / `make test` / `make clean` |

## How to Extend

**Add a new stat metric:**
Add a function to `internal/stats/passatk.go` (for pass-rate metrics) or create a new file under `internal/stats/`. Follow the pattern: pure function, `(result, error)` return, validate inputs and return `ErrInvalidInput` for bad arguments.

**Add a new storage operation:**
Add a method on `*Store` in `internal/storage/sqlite.go`. Use parameterized queries (`?` placeholders). If a new table is needed, add a `CREATE TABLE IF NOT EXISTS` statement to the `migrate()` function.

**Add a new data model:**
Add a struct to `internal/storage/models.go` with `json` tags matching the database column names.

**Add a CLI command:**
Create `main.go` at the root and a `cmd/` package. Each subcommand opens `storage.Open`, calls stats functions, and prints results. Follow the existing pattern of returning full `VerdictResult` or `RunSummary` structs for formatting.

## Testing

Run all tests:
```
make test
# equivalent to: go test ./...
```

Run a specific package:
```
go test ./internal/stats/...
go test ./internal/storage/...
```

Add new tests alongside the source file as `<file>_test.go`. Use table-driven tests. The `Bootstrap` function accepts a `*rand.Rand` — pass `rand.New(rand.NewSource(42))` in tests for deterministic results.
