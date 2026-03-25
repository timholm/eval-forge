# eval-forge

Statistically rigorous evaluation harness for agentic AI systems.

## What it does

eval-forge adds statistical rigor to AI benchmark runs by computing pass@k and pass^k metrics with confidence intervals, running power analysis to determine whether measured improvements are real or noise, and storing results in SQLite for comparison across runs. It implements the unbiased pass@k estimator from Chen et al. and the Interquartile Mean (IQM) method introduced in "Deep Reinforcement Learning at the Edge of the Statistical Precipice" (Agarwal et al., 2021), preventing teams from shipping benchmark noise as engineering progress.

## Install

```
go install github.com/timholm/eval-forge@latest
```

Or build from source:

```
git clone https://github.com/timholm/eval-forge.git
cd eval-forge
make build
```

## Usage

**Compute pass@k for a set of tasks:**

```go
import "github.com/timholm/eval-forge/internal/stats"

// 3 tasks, each attempted 10 times with 2, 4, 6 successes respectively
successes := []int{2, 4, 6}
totals    := []int{10, 10, 10}

p1, _ := stats.PassAtKFromTrials(successes, totals, 1)
p5, _ := stats.PassAtKFromTrials(successes, totals, 5)
// p1 ≈ 0.356, p5 ≈ 0.878
```

**Compare two runs and get a statistical verdict:**

```go
// baseline: 40 successes out of 100 trials
// treatment: 52 successes out of 100 trials
result := stats.CompareRuns(40, 100, 52, 100, 0.05, 0.80)
fmt.Println(result.Verdict)  // "SIGNIFICANT", "NOISE", "INSUFFICIENT", or "REGRESSION"
fmt.Println(result.Message)
fmt.Printf("p-value: %.4f\n", result.PValue)
```

**Store runs and retrieve summaries:**

```go
import "github.com/timholm/eval-forge/internal/storage"

store, _ := storage.Open("evals.db")
defer store.Close()

run, _ := store.CreateRun(storage.Run{Name: "v1.2-experiment", HarnessID: "swebench"})
task, _ := store.CreateTask(storage.Task{RunID: run.ID, TaskID: "django__django-11179"})
store.CreateTrial(storage.Trial{TaskID: task.ID, Attempt: 1, Success: true, Score: 1.0})

summary, _ := store.RunSummaryFor(run.ID)
fmt.Printf("pass@1=%.3f pass@5=%.3f IQM=%.3f\n", summary.PassAt1, summary.PassAt5, summary.IQMScore)
```

## API

### `internal/stats`

#### Pass@k

```go
// Unbiased pass@k estimator (Chen et al., 2021)
func PassAtK(n, c, k int) (float64, error)

// Average pass@k across multiple tasks
func PassAtKFromTrials(successes []int, totals []int, k int) (float64, error)

// Convenience wrapper for a single task's boolean outcome slice
func PassAtKSingle(outcomes []bool, k int) (float64, error)

// pass^k: fraction of tasks solved with at least one success in k attempts
func PassKCoverage(outcomes [][]bool, k int) (float64, error)

// Interquartile Mean — robust aggregate score (trims bottom/top 25%)
func IQM(values []float64) (float64, error)
```

#### Confidence Intervals

```go
// Wilson score CI for a proportion
func WilsonCI(successes, n int, alpha float64) (lower, upper float64)

// 95% Wilson CI convenience wrapper
func ProportionCI(successes, n int) (lower, upper float64)

// Normal approximation CI for a mean
func MeanCI(mean, stddev float64, n int, alpha float64) (lower, upper float64)

// Pass@k point estimate + Wilson CI
func PassAtKCI(successes []int, totals []int, k int, alpha float64) (StatResult, error)
```

#### Bootstrap

```go
// Percentile bootstrap CI for the mean of a float64 slice
func BootstrapMeanCI(values []float64, nResamples int, alpha float64, rng *rand.Rand) (StatResult, error)

// Percentile bootstrap CI for pass@k
func BootstrapPassAtKCI(successes, totals []int, k, nResamples int, alpha float64, rng *rand.Rand) (StatResult, error)
```

#### Power Analysis & Comparison

```go
// Minimum sample size for a two-proportion z-test (Cohen 1988)
func MinSampleSize(p1, p2, alpha, power float64) (PowerAnalysis, error)

// Statistical power for a given n
func ComputePower(p1, p2, alpha float64, n int) float64

// Two-proportion z-test; returns z-statistic and two-tailed p-value
func ZTestTwoProportions(s1, n1, s2, n2 int) (z, pvalue float64)

// Full comparison returning SIGNIFICANT / NOISE / INSUFFICIENT / REGRESSION
func CompareRuns(baseSucc, baseN, treatSucc, treatN int, alpha, minPower float64) VerdictResult
```

#### Types

```go
type StatResult struct {
    Estimate float64
    Lower    float64
    Upper    float64
    Alpha    float64
}

type PowerAnalysis struct {
    BaselineRate  float64
    TreatmentRate float64
    Alpha         float64
    Power         float64
    RequiredN     int
    ActualPower   float64
    EffectSize    float64 // Cohen's h
}

type VerdictResult struct {
    Verdict       Verdict  // SIGNIFICANT | NOISE | INSUFFICIENT | REGRESSION
    ZScore        float64
    PValue        float64
    BaselineCI    StatResult
    TreatmentCI   StatResult
    PowerAnalysis PowerAnalysis
    Message       string
}
```

### `internal/storage`

```go
func Open(path string) (*Store, error)
func (s *Store) Close() error

func (s *Store) CreateRun(r Run) (Run, error)
func (s *Store) GetRun(id int64) (Run, error)
func (s *Store) ListRuns() ([]Run, error)

func (s *Store) CreateTask(t Task) (Task, error)
func (s *Store) CreateTrial(t Trial) (Trial, error)

func (s *Store) RunSummaryFor(runID int64) (RunSummary, error)
```

## Architecture

```
eval-forge/
├── internal/
│   ├── stats/
│   │   ├── passatk.go      — pass@k, pass^k, and IQM metrics
│   │   ├── confidence.go   — Wilson CI, normal CDF/quantile, PassAtKCI
│   │   ├── bootstrap.go    — percentile bootstrap CI for mean and pass@k
│   │   └── power.go        — power analysis, z-test, CompareRuns verdict engine
│   └── storage/
│       ├── models.go       — Run, Task, Trial, RunSummary data types
│       └── sqlite.go       — SQLite store with schema migration and CRUD
├── go.mod
└── Makefile
```

## References

### Research Papers

- [arXiv:2602.07150](https://arxiv.org/abs/2602.07150) — primary source for the statistical evaluation framework implemented in this project
- [arXiv:2108.13264](https://arxiv.org/abs/2108.13264) — "Deep Reinforcement Learning at the Edge of the Statistical Precipice" (Agarwal et al., 2021); source of the IQM metric and stratified bootstrap CI methodology
- [arXiv:2503.16589](https://arxiv.org/abs/2503.16589) — evaluation methodology for agentic systems
- [arXiv:2511.08042](https://arxiv.org/abs/2511.08042) — pass@k and pass^k metric analysis
- [arXiv:2109.12742](https://arxiv.org/abs/2109.12742) — statistical methods for LLM evaluation
- [arXiv:2509.19743](https://arxiv.org/abs/2509.19743) — agentic benchmark design
- [arXiv:2603.18985](https://arxiv.org/abs/2603.18985) — CI/CD gating for AI systems
- [arXiv:2505.19662](https://arxiv.org/abs/2505.19662) — power analysis for AI evaluation

## License

MIT
