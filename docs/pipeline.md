# Analyzer pipeline

The public `analyzer` package validates configuration and flags.
`internal/registry` resolves enabled IDs. `internal/rules/register.go` schedules
each checker once when any of its IDs is enabled. An empty selection skips
directive validation and analysis.

For a nonempty selection, `internal/reporting` validates all standalone skip
directives before discovery. It filters disabled IDs, applies directives by
primary physical line and ID, then removes exact duplicates. Different ranges,
related locations and suggested fixes remain distinct. Rules decide when a
prior error makes another check meaningless.

## Execution order

`internal/execution` creates one context per package analysis. Every rule
group uses that context. A second run gets a fresh context and reporter.

1. For each discovered suite, run suite checks, parallel checks, then
   `AfterParallel`. Parallel checks share one lifecycle model per suite.
   TESTO020 runs last in this group to preserve diagnostic order.
2. Run checks follow the order of discovered calls.
3. Package checks run in registration order.

## Shared inputs

The context builds each input at most once, on first use.

| Input | When it is needed |
| --- | --- |
| `Suites()` | Suite and parallel checks, Sleep and Fatal, or linking discovered runs |
| `Runs()` | Run checks. Discovery uses call facts and links exact local suite types when it finds a run. |
| `CallFacts()` | Run and package checks, plus Allure operation analysis for matching suites |
| `LocalCalls()` | Sleep, Fatal and the Allure operation walker |

TESTO027 visits lexical bodies once per available depth budget. TESTO032
tracks direct argument and receiver bindings per call, evaluates goroutine
inputs in the caller and resets asynchronous state at supported literal
runner callbacks. These checks and the Allure walker share the same index of
local declarations. Each retains its own traversal state and helper semantics.

The `run_pipeline`, `reporting`, `run_links` and `shared_analysis` fixtures check
these boundaries. `TestAnalysisDependencies` counts input builds across rule
selections and repeated runs.

## Measuring prerequisites

`BenchmarkSharedAnalysis` enables TESTO027 and TESTO029–032 on 2 or 100
suites sharing a helper. Both inputs must emit exactly five diagnostics per
iteration. Use `TestAnalysisDependencies` to verify how often inputs are built.

```sh
go test ./analyzer -run '^$' -bench '^BenchmarkSharedAnalysis$' -benchmem -benchtime=200ms -count=3
```

Run on preloaded packages (package loading and type checking are excluded):

```sh
go test ./analyzer -run '^$' -bench '^BenchmarkPipelineSelections$' -benchmem -benchtime=300ms -count=3
go test ./analyzer -run '^$' -bench '^BenchmarkPipelinePrerequisites$' -benchmem -benchtime=300ms -count=3
```

These benchmarks use synthetic preloaded packages, so they do not measure CLI
latency. The embedded-suite fixture has no run calls; run discovery measurements
on it do not establish performance on call-heavy packages. Record the checkout
revisions, Go version, hardware and sampling parameters when comparing results.

See [Contributing](../CONTRIBUTING.md#benchmarks) for full analyzer benchmarks.

## Structure-rule benchmark

```sh
go test ./analyzer -run '^$' -bench '^BenchmarkStructureSharedHelper$' -benchmem -benchtime=100ms -count=2
```

This compares registry defaults with TESTO029–031 enabled, using the same helper
from 1, 10 and 100 tests, plus a three-helper chain and a cycle.
Exact operation symbols use a map lookup. Only wildcard patterns require a scan.
Loading and type checking are excluded. Structure checks share one lazy walker across Allure suites in an analyzer
invocation. The walker gets call facts and local declarations from the context and
caches context-independent helper operations and phase events. Each use rebases
the callsite and outer coverage without mutating the cached summary.
Shallow summaries retain uncovered local call edges. TESTO029/031
expand them per outer callsite, skipping cycles and repeated diamond paths.
Only direct summary events enter TESTO030. Paths show intermediate calls
and the original operation in related information. State is not shared between analyzer runs.

When TESTO030 is disabled, the shared coverage walker does not collect phase
events, including in cached helper summaries.
