# Contributing

See [AGENTS.md](AGENTS.md) for repository guidelines, review and release procedures.
See [architecture](docs/architecture.md) for package responsibilities and shared data.
The [analyzer pipeline](docs/pipeline.md) describes execution and diagnostic ownership.

## Build locally

Use the Go version required by [go.mod](go.mod):

```sh
go build -o bin/testolint ./cmd/testolint
./bin/testolint ./...
```

## CLI releases

After the [release review](AGENTS.md#pre-release-review) and explicit approval,
pushing a new stable `vX.Y.Z` tag runs the existing CI suite and builds the
standalone CLI for macOS and Linux on amd64 and arm64. The release includes
four `testolint-X.Y.Z-OS-ARCH.tar.gz` archives and `SHA256SUMS`. Verify with
`shasum -a 256 -c SHA256SUMS` in the directory containing all four archives.
The [shared tap](https://github.com/nashabanov/homebrew-tap) checks them
independently. Go module and golangci-lint installs still use the tagged source.

Rehearse locally with `python3 scripts/release.py build "$tag" "$out"` using a
stable tag string and a fresh output directory. This does not publish anything.
Rerun the failed workflow to resume its own draft. Existing notes and extra
files are retained. A conflicting asset, a manually prepared draft or a
published release missing files requires review. Never replace released files.

## Rule and discovery changes

Implement checks in the relevant family under `internal/rules/`. Declare the
ID and defaults in `internal/registry/metadata.go`, then register the checker
in `internal/rules/register.go`. Use the supplied `execution.Context` for suite
models, runs, call facts and local function bodies. Keep traversal state local
to the checker.

1. Add an end-to-end fixture in `analyzer/testdata/src/`, with `// want "TESTOxxx..."`
   diagnostics and a valid example without a diagnostic. Register new fixture
   packages in `analyzer/analyzer_test.go`.
2. Run the fixture before implementation and observe the expected diagnostic
   failure. Loading or compilation errors do not count as the red phase.
3. Make the smallest implementation change, then rerun the fixture and full suite.

```sh
go test ./analyzer -run '^TestAnalyzer/<fixture>$' -count=1
```

CLI and plugin changes likewise require end-to-end tests first in
`cmd/testolint/main_test.go` or `plugin/golangci/integration_test.go`.
Keep rule IDs stable and update the [catalog](docs/rules.md) and affected rule
pages when behavior changes. Documentation checks compare the catalog with the registry.

## Checks

Format modified Go files with `gofmt`, then run:

```sh
make test
go vet ./...
make lint
go mod tidy -diff
```

`make lint` requires golangci-lint v2. Tests cover analyzer diagnostics and CLI
exit codes using real Testo fixtures. The external plugin test is skipped unless
`TESTOLINT_GOLANGCI_BINARY` is set; a skip does not verify integration.

## Coverage

```sh
make test-cov
go tool cover -html=coverage.out
```

`make test-cov` runs the root module's tests without caching, writes `coverage.out`
and a per-function summary in `coverage.txt`, and requires at least **80% total
statement coverage**. The target instruments all root-module packages with
`-coverpkg=./...` so analyzer fixtures cover the internal packages they use.
The threshold counts each source block once, weighted by its statement count.
A block is covered if any test binary executed it. Both reports
are ignored by Git.

CI runs the same target and uploads `coverage.out` using
[Codecov's GitHub Action](https://github.com/codecov/codecov-action/tree/v5), as in
conformly. To enable uploads, activate `nashabanov/testolint` in Codecov and add
its upload token as the GitHub Actions secret `CODECOV_TOKEN`. Fork pull requests
do not receive repository secrets; tokenless uploads depend on Codecov's settings.
The local 80% gate runs independently of Codecov. Upload errors use the action's
default non-blocking behavior.

CLI tests build and execute a separate binary without coverage instrumentation,
so `cmd/testolint` appears as 0% despite its end-to-end tests. Execution inside
the external custom golangci-lint binary is also outside this profile. Those
integration checks still run separately in CI; this report does not measure them.

## Plugin integration

From the checkout root, install the bootstrap and build local sources using the
checked-in `.custom-gcl.yml`:

```sh
curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b ./bin/bootstrap v2.14.0
./bin/bootstrap/golangci-lint custom -v
GOLANGCI_LINT_CACHE="$(mktemp -d)" \
TESTOLINT_GOLANGCI_BINARY="$PWD/bin/golangci-lint" \
go test ./plugin/golangci -run '^TestIntegration' -count=1 -v
(cd plugin/golangci/testdata/integration && go test ./clean -count=1)
```

Rebuild after source changes. CI builds the custom binary and runs integration
checks; an older binary does not verify the current checkout.

### Checking the Testo matrix

Build the custom binary above from the current sources first. From the
checkout root, run the following in a temporary copy for each exact version.
The two nested modules resolve independently. A fresh lint cache avoids
stale results when different local builds have the same custom version.
These synthetic violations are analyzed statically. Only the clean package
runs its tests in the fixture modules.

```sh
set -eu
export GOWORK=off
export GOTOOLCHAIN=go1.27.1
export TESTOLINT_GOLANGCI_BINARY="$PWD/bin/golangci-lint"
go version
"$TESTOLINT_GOLANGCI_BINARY" version
base=$(mktemp -d)
echo "Temporary copies and caches in $base"
for v in v1.8.0 v1.9.0; do
 (
 root="$base/$v"
 mkdir "$root"
 cp -R analyzer internal cmd plugin go.mod go.sum "$root/"
 cd "$root"
 export GOLANGCI_LINT_CACHE="$base/cache-$v"
 fixture=plugin/golangci/testdata/integration
 for mod in "$fixture" "$fixture/testdata/style";do
 (
 cd "$mod"
 go mod edit -require=github.com/ozontech/testo@$v
 go mod download github.com/ozontech/testo@$v
 go list -m github.com/ozontech/testo
 test "$(go list -m -f '{{.Version}}' github.com/ozontech/testo)" = "$v"
 if [ "$mod" != "$fixture" ];then
 go list -m github.com/ozontech/testo-allure
 test "$(go list -m -f '{{.Version}}' github.com/ozontech/testo-allure)" = v1.5.0
 go test ./... -run '^$' -count=1
 else
 go test ./clean -count=1
 fi
 )
 done
 go test ./cmd/testolint -count=1 -v
 go test ./plugin/golangci -run '^TestIntegration' -count=1 -v
 )
done
```

## Benchmarks

Run analyzer benchmarks with `make bench`. They report time and allocations for
packages without Testo, valid suites, invalid signatures, and embedded suites with
promoted parameterized tests and case providers, each at sizes 1, 10 and 100.
Complex workloads have one base and one derived suite per size unit. Inputs use
the local Testo stub; source generation, package loading, type checking and an
initial diagnostic-count check are excluded. Each measured iteration runs the
complete default analyzer; diagnostic formatting and deduplication are included,
while the report callback only counts diagnostics. CLI and golangci-lint startup,
loading, and output rendering are not measured.

For repeated samples or comparisons with `benchstat`:

```sh
make bench BENCH_ARGS='-count=5 -benchtime=1s' > before.txt
# Repeat after the change, saving to after.txt.
benchstat before.txt after.txt
```

See [pipeline benchmarks](docs/pipeline.md#measuring-prerequisites) for selection
and prerequisite measurements.

## Go analysis drivers

The analyzer is available as `analyzer.Analyzer` for standard `go/analysis` drivers.
Use `analyzer.New(analyzer.Config{...})` for an independently configured instance;
`analyzer.Analyzer` retains default behavior and has no mutable selection flags.
