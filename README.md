# testolint

[![CI](https://github.com/nashabanov/testolint/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/nashabanov/testolint/actions/workflows/ci.yml)
[![Codecov](https://codecov.io/github/nashabanov/testolint/graph/badge.svg?branch=main)](https://codecov.io/github/nashabanov/testolint)
[![Latest release](https://img.shields.io/github/v/release/nashabanov/testolint)](https://github.com/nashabanov/testolint/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A Go linter for tests written with [Testo](https://github.com/ozontech/testo).
It finds incorrect suite signatures, parameter providers and lifecycle usage
without running tests, with optional formatting and test structure checks for Testo Allure.

## Installation

The CLI uses Go to load packages. It requires Go 1.27.1 or newer.

### Homebrew

On macOS or Linux (arm64 and amd64), install the standalone CLI from the
[shared tap](https://github.com/nashabanov/homebrew-tap).

```sh
brew install nashabanov/tap/testolint
testolint ./...
```

The fully qualified install trusts just this formula. Homebrew supplies Go.
Use `brew upgrade testolint` to update or `brew uninstall testolint` to remove it.

### Go

```sh
go install github.com/nashabanov/testolint/cmd/testolint@latest
testolint ./...
```

Run from your Go project directory. Add `go env GOBIN` (or `$(go env GOPATH)/bin`
when GOBIN is empty) to `PATH` if needed.

### golangci-lint

Build a custom golangci-lint v2 binary with testolint using the
[plugin setup guide](docs/golangci-lint.md). YAML alone cannot add the plugin
to a stock binary.

## Example

A provider must return values assignable to its parameter field:

```go
type Suite struct{ testo.Suite[*testo.T] }

func (Suite) TestAge(t *testo.T, p struct{ Age int }) {}
func (Suite) CasesAge() []string { return []string{"18"} } // TESTO004
```

Fix the provider by returning integers:

```go
func (Suite) CasesAge() []int { return []int{18} }
```

See [TESTO004](docs/rules/TESTO004.md) for the diagnostic and a complete source example.

## Usage

```sh
testolint ./...
testolint ./internal/integration
```

Test files are included by default; packages must load and type-check first.
Normal CLI runs exit 0 for clean code and 3 for diagnostics; see
[all exit codes](docs/contract.md#driver-results). `testolint -h` lists flags.
The same commands work in CI.

## Rule configuration

```sh
# Disable a policy check while keeping the other defaults.
testolint -disable=TESTO006 ./...
# Enable Allure formatting checks and apply available fixes.
testolint -enable=TESTO025,TESTO026 -fix ./...
```

See [configuration](docs/configuration.md) for CLI and YAML settings.

See the [changelog](CHANGELOG.md) for upgrade notes.

## Rules

The [rule catalog](docs/rules.md) lists all 32 checks, examples and remedies.
The 25 defaults remain enabled. Six style checks and
[TESTO032](docs/rules/TESTO032.md) are opt-in. TESTO032 tracks Testo Fatal,
FailNow and Skip calls in explicit goroutines through direct local helpers.
Policy findings can flag intentional code and do not necessarily indicate a runtime failure.

<a id="parallel-lifecycle-checks"></a>
<a id="execution-and-cleanup-safety"></a>
<a id="custom-context-and-plugin-construction"></a>
<a id="provider-and-plugin-initialization"></a>
Browse [parallel lifecycle](docs/rules/TESTO014.md),
[execution and cleanup](docs/rules/TESTO018.md),
[context construction](docs/rules/TESTO021.md) and
[provider initialization](docs/rules/TESTO023.md) checks in the catalog.

[TESTO028](docs/rules/TESTO028.md) checks configured
required Allure metadata in valid local tests and their effective BeforeEach.
Unknown sources, context aliases and stored method values suppress unproven
absence. A direct `allure.Step` with a literal callback that does not capture the
parent keeps this check active; see [analysis boundaries](docs/rules/TESTO028.md#analysis-boundaries).

### Allure operation configuration

Optional TESTO029/031 checks support groups of typed client methods and package
functions, with exact exceptions that exclude local helper bodies but still
analyze evaluated receivers and arguments; see [configuration](docs/configuration.md#grouped-operations).
TESTO030 defaults to relaxed Action/Assert sequences; strict AAA is opt-in.
Only explicit Setup establishes preparation order; literal and factory-based
input construction is neutral. Coverage follows local helper chains up to 32 calls. Phase order keeps one
helper transition. Imported bodies remain unavailable.

## Scope and limitations

[TESTO027](docs/rules/TESTO027.md) is enabled by default and follows
direct local helper chains, including nested functions. Reports point to Sleep.

Static checks cover supported source patterns and do not prove race freedom.
Place [`//testolint:skip`](docs/configuration.md#local-suppression) on its own
line to suppress all testolint reports on the next physical line. Add one rule
ID to suppress only that rule. For intentional polling, place the directive
directly above the Sleep call, including inside helpers.

```go
//testolint:skip TESTO027
time.Sleep(interval)
```

See [shared scope](docs/analysis-scope.md),
individual rule boundaries and the [diagnostic contract](docs/contract.md).

### Verified compatibility

Local checks covered the CLI and the golangci-lint plugin with these dependencies.

| Go | Testo | Testo Allure | Custom golangci-lint |
| --- | --- | --- | --- |
| 1.27.1 | 1.8.0 | 1.5.0 | 2.14.0 |
| 1.27.1 | 1.9.0 | 1.5.0 | 2.14.0 |

CI pins Testo 1.8.0. The [local matrix](CONTRIBUTING.md#checking-the-testo-matrix)
checks both the integration module and its nested Allure module.
The minimum Go requirement does not imply verification of every newer toolchain
or dependency version. Other combinations are unverified.

## Development

See [Contributing](CONTRIBUTING.md) for local builds, tests and benchmarks,
the [architecture guide](docs/architecture.md) for package responsibilities,
and the [analyzer pipeline](docs/pipeline.md) for execution order.

## License

[MIT](LICENSE).
