# eval-forge

**Language:** Go
**Source:** https://arxiv.org/abs/2602.07150
**Estimated lines:** 5500

## Problem

AI labs and engineering teams ship agentic system improvements based on benchmark results that are statistically indistinguishable from noise, wasting engineering cycles and misleading product decisions.

## Solution

EvalForge is a CLI tool and CI integration that orchestrates statistically rigorous agentic evaluations. It runs multiple independent trials per task, applies power analysis to determine required sample sizes for claimed effect sizes, computes confidence intervals and pass@k/pass^k envelopes, and produces a verdict on whether a measured improvement is real or noise. It integrates with existing eval harnesses (SWE-Bench, KAMI, custom) as a wrapper that adds statistical rigor without changing the underlying benchmark.

## Expected Files

["main.go","cmd/root.go","cmd/run.go","cmd/compare.go","cmd/report.go","cmd/ci.go","internal/orchestrator/orchestrator.go","internal/orchestrator/parallel.go","internal/orchestrator/retry.go","internal/stats/passatk.go","internal/stats/confidence.go","internal/stats/power.go","internal/stats/bootstrap.go","internal/stats/iqm.go","internal/harness/adapter.go","internal/harness/swebench.go","internal/harness/custom.go","internal/harness/docker.go","internal/divergence/tokenanalysis.go","internal/divergence/trajectory.go","internal/report/html.go","internal/report/json.go","internal/report/github.go","internal/config/config.go","internal/storage/sqlite.go","internal/storage/models.go","internal/ci/github_actions.go","internal/ci/gate.go"]

## Research Papers

This product is based on the following research papers. READ these to understand the technique you are implementing:

- 2602.07150
- 2503.16589
- 2108.13264
- 2511.08042
- 2109.12742
- 2503.16589
- 2108.13264
- 2511.08042
- 2109.12742
- 2509.19743
- 2603.18985
- 2505.19662


## Market Analysis

AI labs, agentic AI startups, and enterprise ML teams evaluating LLM-based agents pay $500-2000/month for a SaaS tier that manages orchestration and stores historical eval data, with an open-core CLI that's free for local use. The moat is the statistical engine combining power analysis, adaptive run budgets, and trajectory divergence detection into a single workflow that replaces ad-hoc eval scripts — teams won't rebuild this themselves when they can get authoritative CI gates that prevent shipping noise as progress.
