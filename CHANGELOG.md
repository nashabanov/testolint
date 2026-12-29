# Changelog

## Unreleased

### Added

- Added `testolint --version` and stable-tag CLI releases with SHA-256 checksums
  for macOS and Linux on arm64 and amd64.
- Documented Homebrew installation alongside Go and the release retry procedure.

## 0.11.2

### Changed

- Added an architecture guide and a shared-analysis benchmark command.
  The Testo compatibility instructions now copy the internal packages
  needed to build the CLI and plugin.
- Organized all 32 rules into six families under `internal/rules`. The
  `analyzer` package retains the public Go API and flag handling. Fatal and
  Allure share symbol resolution in `internal/calls`.
- Updated the contributor guide, repository map and pipeline documentation
  for rule registration and lazy analysis.
- Moved the analysis context, rule pipeline and parallel lifecycle model to
  `internal/execution`. All rule groups receive the same context during a run.
- Moved rule selection and ID validation to `internal/registry`. Configurable
  suite checks now use registered factories. Added tests for execution order,
  per-run isolation and selection conflicts, and updated the repository map.
- Centralized diagnostic formatting, rule filtering, skip directives and
  deduplication in `internal/reporting`. Configuration and reporting share
  the rule metadata in `internal/registry`.
- Added a regression fixture for disabled diagnostics and skip directives
  when multiple IDs share a checker. Updated the repository map.
- Moved suite, method and run discovery into `internal/discovery`. Run
  discovery now links local suite models before returning them to the
  analysis context. Added regression coverage and updated the repository map.
- Extracted Testo suite and run types into `internal/model` and shared call
  analysis into `internal/calls`. The public analyzer API is unchanged.
- Updated `make test-cov` and the contributor guide to account for internal
  packages exercised by analyzer fixtures. The 80% threshold counts each
  source block once across test binaries.
- Moved Allure walker creation into the rule family. Each analysis keeps
  its own helper summaries and traversal state.
- Added a regression fixture for TESTO027 and TESTO029–032 that checks
  diagnostic order and related locations when suites share a helper.

### Performance

- Build suite and run models, call facts and the local function index on
  demand, at most once per package analysis. Sleep, Fatal and Allure checks
  now reuse the same call facts and function bodies.
- Added a benchmark for combined Sleep, Fatal and Allure analysis across
  2 and 100 suites sharing a helper.

## 0.11.1

### Changed

- Organized all 32 rules into six families under `internal/rules`. The
  `analyzer` package retains the public Go API and flag handling. Fatal and
  Allure share symbol resolution in `internal/calls`.
- Updated the contributor guide, repository map and pipeline documentation
  for rule registration and lazy analysis.
- Centralized diagnostic formatting, rule filtering, skip directives and
  deduplication in `internal/reporting`. Configuration and reporting share
  the rule metadata in `internal/registry`.
- Added a regression fixture for disabled diagnostics and skip directives
  when multiple IDs share a checker. Updated the repository map.
- **Breaking change in the CLI and golangci-lint plugin.** Replace
  `//testolint:ignore-next-line TESTO027 reason` with `//testolint:skip TESTO027`.
  Move explanations above the directive. The old syntax now fails analysis.
  Use `//testolint:skip` to suppress all testolint reports on the next physical
  line, or supply one ID to suppress only that rule.
- Updated suppression examples and removed testolint release numbers from
  the README and reference documentation.

## 0.11.0

### Changed

- Organized all 32 rules into six families under `internal/rules`. The
  `analyzer` package retains the public Go API and flag handling. Fatal and
  Allure share symbol resolution in `internal/calls`.
- Updated the contributor guide, repository map and pipeline documentation
  for rule registration and lazy analysis.
- Centralized diagnostic formatting, rule filtering, skip directives and
  deduplication in `internal/reporting`. Configuration and reporting share
  the rule metadata in `internal/registry`.
- Added a regression fixture for disabled diagnostics and skip directives
  when multiple IDs share a checker. Updated the repository map.
- **TESTO027 is enabled by default and now follows local helper chains.**
  Upgrading can reveal new findings in existing helpers. Each `time.Sleep`
  is reported once at the call itself, with the caller path attached.
- TESTO029 and TESTO031 follow local helper chains and report uncovered
  operations at the outer callsite. Related locations show intermediate
  calls and the operation. TESTO030 still follows only one helper for phase order.

### Added

- Both drivers support `//testolint:ignore-next-line` with one rule ID and
  a required reason. It applies only to the next physical line. Invalid
  directives fail analysis when any rule is enabled. For intentional polling,
  place the directive directly above the call in the helper.

```go
//testolint:ignore-next-line TESTO027 bounded polling interval
time.Sleep(interval)
```

- Opt in with `-enable=TESTO032` or plugin `enable: [TESTO032]` to detect
  Testo `Fatal`, `Fatalf`, `FailNow`, `Skip`, `Skipf` and `SkipNow` in user
  goroutines, including calls through local helpers. The 25 defaults are unchanged.

### Fixed

- TESTO028 checks the parent header across a direct Allure Step with a
  literal callback that does not capture the parent. Child metadata cannot
  satisfy the parent header.

### Analysis and compatibility

- Added bounded local call resolution, parameter and receiver tracking,
  and benchmarks for shared helpers, chains and cycles. Exact operation
  lookups now bypass wildcard scans.
- Verified the CLI and a rebuilt custom golangci-lint 2.14.0 with Go 1.27.1,
  Testo 1.8.0 and 1.9.0, and Allure 1.5.0. Added real-Allure helper and
  dot-import fixtures, documented analysis boundaries and updated the
  integration instructions to run all plugin tests with a fresh cache.

## 0.10.0

### Added

- Four opt-in Allure style rules:
  - TESTO028: require configured metadata in tests or BeforeEach.
  - TESTO029: require Step/Setup coverage for configured actions.
  - TESTO030: check phase order, with optional strict Action-before-Assert ordering.
  - TESTO031: require Step/Setup coverage for native Allure, testify and custom assertions.
- Shared CLI/plugin style settings: required metadata groups, action/assertion
  patterns and ignore exceptions. CLI supports `-style-config` and `-phase-order-strict`.
- Configurable metadata methods for TESTO025 header formatting.

### Changed

- Organized all 32 rules into six families under `internal/rules`. The
  `analyzer` package retains the public Go API and flag handling. Fatal and
  Allure share symbol resolution in `internal/calls`.
- Updated the contributor guide, repository map and pipeline documentation
  for rule registration and lazy analysis.
- Centralized diagnostic formatting, rule filtering, skip directives and
  deduplication in `internal/reporting`. Configuration and reporting share
  the rule metadata in `internal/registry`.
- Added a regression fixture for disabled diagnostics and skip directives
  when multiple IDs share a checker. Updated the repository map.
- Reuse analysis results for structure checks and local helpers.
- Consolidate rule documentation, configuration examples and analysis limitations
  for 0.10.0.

## 0.9.0

### Fixed

- Skip malformed test names in TESTO027 instead of treating them as hooks and
  cascading after TESTO007. Add analyzer and real-Testo CLI/plugin regression
  coverage, including sleep-only selection and runtime rejection by Testo.

### Verification and documentation

- Collect uncached Go statement coverage in CI and with `make test-cov`, enforce
  an 80% overall threshold, and upload the profile to Codecov. Document setup
  and the coverage limitations of subprocess integration tests.
- Publish the verified Go/Testo/Allure/custom-plugin compatibility combination,
  distinguishing minimum build requirements from verified versions.
- Run uncached root and real-Testo clean tests, module tidy diff and module
  verification explicitly in CI.
- Remove the roadmap; retain supported behavior and compatibility in the rule
  documentation and README.

### Changed

- Organized all 32 rules into six families under `internal/rules`. The
  `analyzer` package retains the public Go API and flag handling. Fatal and
  Allure share symbol resolution in `internal/calls`.
- Updated the contributor guide, repository map and pipeline documentation
  for rule registration and lazy analysis.
- Centralized diagnostic formatting, rule filtering, skip directives and
  deduplication in `internal/reporting`. Configuration and reporting share
  the rule metadata in `internal/registry`.
- Added a regression fixture for disabled diagnostics and skip directives
  when multiple IDs share a checker. Updated the repository map.
- Enable TESTO027 by default following the maintainer's project audit; document
  CLI and plugin opt-out settings. TESTO025/026 remain opt-in.
- Append a rule-specific documentation link to diagnostic messages and use the
  same link in Diagnostic.URL, preserving IDs and structured report fields.
- Move rule descriptions, examples, remedies and boundaries into 27 ID-based
  documentation pages. Keep README and the old rule index as navigation entries.
- Document the diagnostic/configuration contract, exit codes and 0.9.0 migration.
- Add analyzer and real-Testo CLI/plugin regression coverage for links and sleep
  defaults/opt-out, registry/documentation consistency checks, and verify repeated
  style fixes leave source unchanged and the fixed real-Allure fixture runs.

- Reuse pipeline suite models in TESTO027 without changing diagnostic order.
- Skip analysis for empty rule selections and collect call facts/run models only
  for execution groups that consume them.
- Document pipeline prerequisites, diagnostic ownership and execution order; add
  selection/prerequisite benchmarks and an empty-pipeline regression test.

## 0.8.2

### Added

- Add opt-in TESTO027 (no-sleep), recommending polling or condition-based waiting
  in Testo tests, hooks and inline callbacks. Default enablement is planned for 0.9.0.
- Recognize t.Parallel() as TESTO025 header metadata.
- Add regression fixtures, rule examples and documentation for these checks.
- Keep local release review reports out of commits and ignore their filenames.

## 0.8.1

### Added

- Verify opt-in style diagnostics and golangci-lint auto-fixes against real
  Testo v1.8.0 and Testo Allure v1.5.0 in a dedicated integration module.
- Correct documentation rule counts, defaults and configuration links; document
  style precision limits.

- Make the Allure fixture module independently loadable with an explicit local
  Testo dependency, including editor import resolution.

- Add opt-in style rules TESTO025 (blank-after-header) and TESTO026
  (blank-between-steps) for Testo Allure tests, with suggested blank-line fixes
  preserving comments and LF/CRLF. Add e2e diagnostic and golden fix fixtures,
  configuration coverage, CLI `-fix` end-to-end coverage, and rule documentation.

- Add analyzer benchmarks for no-Testo, valid, diagnostic-heavy and embedded
  parameterized workloads at three sizes, excluding package loading and type
  checking. Add `make bench` with `BENCH_ARGS` and comparison instructions.

## 0.8.0

### Added

- Add independent analyzer construction with validated enable/disable selections
  and a disable-all opt-in mode. Reject unknown/duplicate IDs and conflicting
  selections before package analysis through CLI flags and plugin settings.
- Replace the unused runRules registration accessor with registry-based selection.
- Select individual diagnostic IDs from shared execution/construction checkers,
  running each selected checker once and retaining existing suppression and
  diagnostic ownership. Keep all 24 rules enabled by default.
- Add config_selection, config_reverse and config_none analyzer fixtures,
  instance-isolation checks, and real-Testo CLI/plugin configuration tests.
  Run the new custom-plugin configuration boundary tests in CI.
- Document both configuration interfaces, migration, rule names/classes/defaults,
  and per-rule violation/valid examples, remedies and precision limits. Check
  documentation metadata and example coverage against the registry.
- Classify TESTO012 and TESTO014–016 as policy to reflect their intentional-safe
  and conservative ownership boundaries; retain their existing default enablement.

### Refactoring

- Route all rule diagnostics through shared report/reportf helpers, deriving the
  message prefix, Category and documentation URL from the rule registry. Preserve
  existing messages, positions and caller-supplied diagnostic context.
- Deduplicate complete diagnostics without discarding distinct ranges, related
  locations or suggested fixes. Add helper tests and e2e metadata assertions;
  document the category and documentation URL conventions.

- Centralize all 24 rule metadata records and ordered checker registrations in
  a static internal registry. Preserve execution groups and register multi-ID
  checkers once, without changing diagnostics.
- Check metadata, default enablement, unique registrations, emitted diagnostic
  IDs and README rule coverage in registry tests.

## 0.7.0

### Added

- TESTO023: report a used provider dereferencing a fresh suite’s nil pointer
  field before its direct BeforeEach allocation; require a default, zero-safe
  BeforeAll path, one provider and valid collection signatures. Preserve dynamic providers,
  constructor initialization, earlier provider setup, unknown instance history
  and BeforeAll setup.
- TESTO024: report direct nil comparisons on unchanged Plugin parent interfaces
  in local implementations reached by valid Testo construction roots. Support
  concrete generics and pointer/value implementations; skip explicit local
  method references, reassigned/address-taken parameters and unknown graphs.

### Changed

- Organized all 32 rules into six families under `internal/rules`. The
  `analyzer` package retains the public Go API and flag handling. Fatal and
  Allure share symbol resolution in `internal/calls`.
- Updated the contributor guide, repository map and pipeline documentation
  for rule registration and lazy analysis.
- Centralized diagnostic formatting, rule filtering, skip directives and
  deduplication in `internal/reporting`. Configuration and reporting share
  the rule metadata in `internal/registry`.
- Added a regression fixture for disabled diagnostics and skip directives
  when multiple IDs share a checker. Updated the repository map.
- Extend TESTO010 to built-in make of slices with constant zero length and an
  omitted or constant nonnegative capacity. Share proven emptiness with parallel
  lifecycle multiplicity; preserve silence for unknown lengths/capacities.
- Link run calls to exact local suite models without broadening suite discovery.

### Tests and documentation

- Add provider_before_each, plugin_parent_nil and empty_make_shadow analyzer
  fixtures; extend empty_cases and parallel_coverage with regression boundaries.
- Add real-Testo provider panic, constructor/BeforeAll initialization, typed-nil
  root/child parent and intentional future global Options reproductions. Extend
  CLI/plugin assertions to 29 diagnostics with exact positions and clean cases.
- Document supported patterns, remedies and limitations; defer the ambiguous
  global-options policy without assigning it a diagnostic ID.
- Remove LateAnnotation and StaticCasesOnly from the roadmap. Number the new,
  unpublished rules consecutively as TESTO023/024; leave deferred ideas unnumbered
  and preserve all published diagnostic IDs.
- Expand the v0.8.0–v1.0.0 roadmap with a static rule registry, standardized
  diagnostics, configuration, measured architecture hardening, an opt-in quality
  research milestone at v0.10.0, and an explicit stability contract.

## 0.6.1

### Refactoring

- Make analyzer models, rule types, fields, methods and run-kind constants
  private; keep `analyzer.Analyzer` as the package's only exported declaration.
- Consolidate shared Testo type, naming and signature semantics in
  `testo_semantics.go` and call facts and interpretation in `calls.go`. Keep
  individual rule files separate.
- Keep suite discovery models independent of parallel-analysis state; build one
  separate lifecycle model per suite and pass it directly to parallel rules.
- Register package-wide execution and construction checks alongside suite and
  run checks, sharing invocation-local call facts and diagnostic deduplication.
  Preserve diagnostic messages, positions and default reporting order.
- Pass all rule groups explicitly through `ruleSet`; build the parallel model
  once per suite only when parallel checks are selected. Keep final suite checks
  after parallel diagnostics to preserve the existing reporting order.

### Tests

- Extend the run_pipeline analyzer fixture with parallel and standalone checks,
  safe examples, teardown diagnostics, phase-order assertions, independent
  package/parallel selection, omitted groups, duplicate registration and
  repeated-pass checks.

## 0.6.0

### Added

- TESTO021: report exported non-pointer fields reached by custom T/plugin
  wiring from typed Testo execution calls, including nested and imported types.
- TESTO022: report active-path type cycles traversed by context initialization;
  ignore inaccessible fields and container contents, and allow repeated types
  on independent branches. Cycles suppress dependent field diagnostics.
- Share construction-root discovery and type traversal for both checks, with
  aliases, pointer/value contexts, concrete generics and local function aliases.
  Skip unknown traversed type parameters and unexecuted Test adapters.

### Tests and documentation

- Add construction analyzer fixtures, generic/imported regression boundaries,
  CLI/plugin diagnostic count and position assertions, and real-Testo runtime
  failures plus safe construction cases.
- Document construction semantics, diagnostic precedence and supported roots.
- Defer experimental TESTO023 after feasibility review; it is outside v0.6.0.
- Limit the roadmap to upcoming v0.7.0–v1.0.0 milestones and deferred work;
  keep completed implementation and release history in the changelog.

## 0.5.0

### Added

- TESTO018: detect direct testo.Run calls on the same unchanged standard context
  inside a registered Cleanup closure.
- TESTO019: detect statically nil callbacks to RunTest and immediately executed
  Test adapters, including direct testing.T.Run arguments. Preserve Run's valid
  nil-as-no-op behavior; do not flag unused/stored Test adapters.
- TESTO020: detect an os.File closed in AfterEach before a direct parallel child
  calls Read, Write or Stat on the same field. Restrict analysis to one regular
  test, default surrounding hooks and complete direct bodies; recommend Cleanup.

### Refactoring

- Share typed call facts, unchanged-local resolution and assignment/address
  invalidation across suite execution discovery and standalone execution checks.
  Keep diagnostic deduplication in the existing analyzer pipeline.
- Centralize suite-run rule registration in runRules.

### Tests and documentation

- Add execution_safety analyzer fixtures, real-Testo runtime reproductions,
  safe examples and CLI/custom-plugin assertions for IDs and source positions.
- Document supported execution patterns, unknown cases and runtime assumptions.
- Add premature_teardown analyzer fixtures, real-Testo closed-file reproduction
  and safe serial/Cleanup runtime checks. Verify os.ErrClosed for Read, Write
  and Stat, plus CLI/plugin diagnostic position and count.
- Update the roadmap for the v0.5.0 implementation.

## 0.4.2

### Fixed

- TESTO017 retains duplicates established before an unsupported AfterEach,
  while treating unknown lifecycle stages as barriers to later diagnostics.
  Lifecycle signature validation remains independent of body support.
- TESTO014–016 use a later execution's understood BeforeEach even when its test
  body is unsupported and does not expose the suite receiver or test context.
  Unknown receiver/context access and known test/AfterEach field replacements
  still suppress unsafe proofs.

### Tests and documentation

- Extend existing analyzer and real-Testo CLI/plugin fixtures, assert diagnostic
  positions and repeated CLI output, and reproduce opaque sibling lifecycle
  ordering and duplicate Parallel with opaque teardown at runtime.
- Document lifecycle-stage boundaries and receiver-ownership assumptions;
  correct the roadmap release baseline and the obsolete review-file reference.

## 0.4.1

### Fixed

- TESTO014–016 recognize later serial executions as possible BeforeEach
  overwriters, respecting Testo's regular-before-parameterized collection order.
- Unknown sibling provider counts no longer hide independently proven shared
  field hazards; distinguish proven empty paths from unknown counts and inspect
  each provider size once per suite.
- Validate BeforeAll/AfterAll signatures without parsing unrelated hook bodies.
- TESTO017 analyzes known test paths independently of unsupported siblings;
  unsupported operations on the target path still suppress the diagnostic.
- Recognize resolved standard context Helper and Logf calls in local timelines.

### Tests and documentation

- Add analyzer coverage regressions, real-Testo serial-order and Cartesian-case
  runtime reproductions, and CLI/custom-plugin expectations.
- Document partial analysis, ordering evidence and retained conservative limits
  in README.md.

## 0.4.0

### Added

- `TESTO014`: shared BeforeEach field reads after proven Parallel suspension.
- `TESTO015`: Cleanup callbacks re-reading replaceable shared fixture fields,
  with precedence over TESTO014 for the same field.
- `TESTO016`: shared BeforeEach storage exposing another test context.
- `TESTO017`: repeated Parallel calls on a single lifecycle/test context.
- Conservative local timelines, resolved context identity, direct receiver-field
  identity and constant literal provider multiplicity for parallel checks.
- Fixture-first regression coverage, real-Testo runtime reproductions, CLI and
  custom golangci-lint coverage, and executable safe serial/local-capture cases.

### Changed

- Organized all 32 rules into six families under `internal/rules`. The
  `analyzer` package retains the public Go API and flag handling. Fatal and
  Allure share symbol resolution in `internal/calls`.
- Updated the contributor guide, repository map and pipeline documentation
  for rule registration and lazy analysis.
- Centralized diagnostic formatting, rule filtering, skip directives and
  deduplication in `internal/reporting`. Configuration and reporting share
  the rule metadata in `internal/registry`.
- Added a regression fixture for disabled diagnostics and skip directives
  when multiple IDs share a checker. Updated the repository map.
- Split TESTO014–017 into four separately registered rules, backed by a shared
  model built once per suite. Separate AST parsing, provider counts and
  shared-field analysis from diagnostic reporting; remove nested parser closures.

### Fixed

- Unknown sibling case counts no longer suppress TESTO017 on a test with its
  own established execution. Preserve suppression for collection errors and
  unknown or empty cases of the checked test.
- Disable golangci-lint's identical-message cap in the integration harness so
  it verifies every expected diagnostic, including four TESTO017 reports.

### Documentation

- Document supported scheduling patterns, remedies and precision boundaries.
- Include the version roadmap and a pre-commit 0.4.0 review report.

## 0.3.0

### Added

- Discover `RunSuite` and `RunSubSuite` using Go types, including generic calls,
  import aliases and unchanged direct local function aliases.
- `TESTO012`: report explicit nil and unchanged local nil suite pointers.
- `TESTO013`: report direct receiver recursion in `BeforeAll` or a sole regular
  test with default preceding hooks; skip execution paths requiring inference.
- Regression fixtures for discovery, both rules, false positives, diagnostic
  positions, deduplication and deterministic execution alongside existing rules.
- CLI and custom golangci-lint integration coverage for both new rules and
  clean execution with real Testo, including bounded receiver recursion.
- Document detection boundaries and Testo v1.8.0 runtime behavior.

### Changed

- Organized all 32 rules into six families under `internal/rules`. The
  `analyzer` package retains the public Go API and flag handling. Fatal and
  Allure share symbol resolution in `internal/calls`.
- Updated the contributor guide, repository map and pipeline documentation
  for rule registration and lazy analysis.
- Centralized diagnostic formatting, rule filtering, skip directives and
  deduplication in `internal/reporting`. Configuration and reporting share
  the rule metadata in `internal/registry`.
- Added a regression fixture for disabled diagnostics and skip directives
  when multiple IDs share a checker. Updated the repository map.
- Add separate run-level rules with shared discovery and diagnostic deduplication,
  keep analysis state local, and modernize loops and test error handling.
- Use the latest published release in installation examples and record pre-release checks.

## 0.2.0

### Added

- `TESTO010`: report providers whose single return statement returns `nil` or an
  empty slice literal, including named slices and aliases. Local promoted
  providers are checked; imported bodies and more complex provider logic are skipped.
- `TESTO011`: report suites with no tests recognized by Testo's naming rules,
  including suites with only hooks or providers.
- Discover suites that indirectly embed `testo.Suite[T]`.
- Check promoted and imported tests, providers, and hooks using Go's pointer
  method set, respecting shadowing and ambiguous methods. Imported method
  diagnostics point to the local suite declaration.
- Repository guidelines for fixture-first TDD, pre-release review, and changelog
  updates before requesting commit approval.

### Fixed

- Discover package-level suite types even when they declare no methods.
  Type aliases do not create duplicate suites.

### Changed

- Organized all 32 rules into six families under `internal/rules`. The
  `analyzer` package retains the public Go API and flag handling. Fatal and
  Allure share symbol resolution in `internal/calls`.
- Updated the contributor guide, repository map and pipeline documentation
  for rule registration and lazy analysis.
- Centralized diagnostic formatting, rule filtering, skip directives and
  deduplication in `internal/reporting`. Configuration and reporting share
  the rule metadata in `internal/registry`.
- Added a regression fixture for disabled diagnostics and skip directives
  when multiple IDs share a checker. Updated the repository map.
- Share provider signature validation between `TESTO004`, `TESTO005`, and
  `TESTO010`, preserving diagnostic messages and behavior.
- Update README installation examples to target v0.2.0 once its tag is published.

## 0.1.0

Initial release.

### Added

- Standalone `testolint` CLI and reusable `go/analysis` analyzer.
- golangci-lint v2 module plugin using the same analyzer and rules as the CLI.
- `TESTO001` and `TESTO002`: validate test and lifecycle hook signatures.
- `TESTO003`, `TESTO004`, and `TESTO005`: validate required field-name providers,
  assignable slice element types, and provider signatures.
- `TESTO006`: report providers unused by test parameters as a linter policy.
- `TESTO007` and `TESTO008`: validate Testo test and provider naming, including
  Unicode suffixes; ignore the method named exactly `Cases`.
- `TESTO009`: report unexported test parameter fields.
- Direct `testo.Suite[T]` discovery, including aliases and pointer embedding,
  with checks for declared pointer and value receiver methods.
- Support named parameter structs, named provider slices, and type aliases.
- Suppress dependent diagnostics for invalid signatures and unexported fields;
  deduplicate identical diagnostics at the same source position.
- Analyzer fixtures, CLI exit-code tests, real-Testo integration fixtures,
  custom golangci-lint integration tests, and CI checks.
- Installation, usage, compatibility, and limitations documentation, with runtime
  semantics checked against Testo v1.8.0.
