# Analyzer architecture

The CLI and golangci-lint plugin both call [`analyzer.New`](../analyzer/config.go).
Other Go analysis drivers can use `analyzer.Analyzer` with default settings.
The public configuration types stay in `analyzer`. The packages under
`internal/` implement the analysis and can evolve independently of that API.

## From configuration to a diagnostic

1. The driver loads and type-checks a package. The analyzer resolves flag
   overrides, validates the style configuration and calls `registry.Select`.
2. [`rules.Build`](../internal/rules/register.go) schedules a checker once
   if any ID it implements is enabled. A checker can produce several IDs.
3. [`execution.Run`](../internal/execution/pipeline.go) skips empty selections.
   Otherwise it validates directives, copies the pass to install a reporter
   and creates one context for this package.
4. The pipeline runs suite, parallel, final suite, run and package checks in
   [the documented order](pipeline.md#execution-order). A suite factory
   creates a fresh checker for each invocation, even for a reused rule set.
5. Rules call `reporting.Reportf` for a simple message or `reporting.Report`
   for a range, related locations or suggested fixes. The reporter filters
   individual IDs, applies skip directives and deduplicates complete
   diagnostics before forwarding them to the driver.

For example, TESTO018 and TESTO019 share a checker. Enabling only TESTO019
schedules the checker once. The reporter drops TESTO018 even when the checker
finds an unsafe cleanup call. A skip directive for TESTO018 leaves TESTO019
visible on the same line.

## Where code belongs

| Package | Responsibility |
| --- | --- |
| [model](../internal/model) | Suite and run types, Testo marker, names and signatures |
| [calls](../internal/calls) | AST and type facts, local function bodies, symbols, helper paths and parameter bindings |
| [discovery](../internal/discovery) | Suite method sets, local declarations, run calls and their links to suites |
| [registry](../internal/registry) | IDs, defaults, documentation links and selection validation |
| [reporting](../internal/reporting) | Diagnostic metadata, physical-line directives, filtering and deduplication |
| [execution](../internal/execution) | Lazy package data, rule groups, execution order and the parallel lifecycle model |
| [rules](../internal/rules) | Checker registration, family-specific traversal and diagnostic decisions |

Registration brings all six rule families together. Execution accepts
a rule set without importing its implementations. Reporting can look up
metadata without loading any rules. These boundaries keep dependencies acyclic.

## Ownership and lifetime

Treat the results of `ctx.Suites()`, `ctx.Runs()`, `ctx.CallFacts()` and
`ctx.LocalCalls()` as read-only. Each accessor initializes its result at most
once, including an empty result. Request inputs only when a check needs them.
Run discovery requests suites only when it finds a run to link. The parallel
model belongs to one suite and is shared by its parallel checks.

The same helper can be called directly, from a goroutine and inside a Step.
All three sites share the declaration indexed by `types.Func.Origin()`.
The path, receiver bindings and coverage at each site can differ. Keep this
state in the walker. Allure caches helper summaries for one configuration
and applies them at each callsite. No checker should retain an analysis pass
or its AST across packages.

| Family | IDs | Main concern |
| --- | --- | --- |
| [suite](../internal/rules/suite) | 001–011 | Test declarations, hooks, parameter fields and providers |
| [parallel](../internal/rules/parallel) | 014–017 | Shared fields and repeated Parallel calls |
| [runner](../internal/rules/runner) | 012, 013, 020, 023 | Suite arguments, recursion and lifecycle ordering |
| [construction](../internal/rules/construction) | 021, 022, 024 | Context construction and plugin wiring |
| [safety](../internal/rules/safety) | 018, 019, 027, 032 | Callbacks, sleeps and goroutines |
| [allure](../internal/rules/allure) | 025, 026, 028–031 | Formatting, metadata, coverage and phase order |

## Adding a rule

Start with the [fixture-first workflow](../CONTRIBUTING.md#rule-and-discovery-changes).
Choose the narrowest execution group that supplies the required model.
For example, a signature check receives a suite directly. It can report at
`method.Pos(suite)` without indexing calls. For a configurable checker that
keeps state across suites, use `execution.SuiteFactory` as in
[StepCoverage](../internal/rules/allure/step_coverage.go).

Add metadata in [metadata.go](../internal/registry/metadata.go), bind the
checker in [register.go](../internal/rules/register.go) and update the
[rule catalog](rules.md) and rule page. Check independent ID selection for
shared checkers. Extend `TestAnalysisDependencies` when a selection changes
which inputs are needed. See [the pipeline benchmarks](pipeline.md#measuring-prerequisites)
for measuring analysis costs.
