# Rule configuration

Rule selection is available in both the CLI and the
[golangci-lint plugin](golangci-lint.md). See the [rule catalog](rules.md) for
individual defaults.

Both integrations use the same selection model:

1. Start with each rule's registry default. TESTO001–024 and TESTO027 are enabled. Style rules and TESTO032 are opt-in.
2. With `disable-all`, start with no rules enabled instead.
3. Apply explicit `enable` and `disable` lists. An ID in both lists is an error,
   regardless of flag or YAML key order. Duplicate and unknown IDs are errors.

IDs are case-sensitive (`TESTO019`). No class changes a rule's default. Empty
lists preserve the starting selection; `disable-all` with no enabled IDs produces
no diagnostics. A disabled prerequisite may still be analyzed to preserve
suppression and diagnostic ownership. For example, disabling TESTO022 does not
make TESTO021 report fields in a construction graph that contains a cycle.
Selecting TESTO018 does not enable TESTO019, even though they share a checker.
Disabling an owning diagnostic does not transfer its reports to another rule.

## CLI

CLI flags take comma-separated lists; whitespace around each ID is trimmed.
Each list flag may appear once. A trailing comma or an empty list element is an
error; `-enable=` and `-disable=` mean empty lists. Invalid settings fail during
flag parsing, before package analysis.

```sh
# Preserve defaults except for two policy checks.
testolint -disable=TESTO006,TESTO012 ./...
# Run only the unused-provider policy.
testolint -disable-all -enable=TESTO006 ./...
# Run only nil-callback and construction-cycle checks.
testolint -disable-all -enable=TESTO019,TESTO022 ./...
```

## golangci-lint

The equivalent plugin configuration goes under the custom linter's `settings`:

```yaml
version: "2"
linters:
  default: standard
  enable: [testolint]
  settings:
    custom:
      testolint:
        type: module
        settings:
          disable-all: true
          enable: [TESTO019, TESTO022]
          disable: []
```

Plugin lists must be YAML sequences of exact IDs, and `disable-all` must be a
boolean. Unknown setting names, invalid types, unknown/duplicate IDs and conflicts
are rejected when the plugin is constructed. Each driver uses a separate analyzer
instance. For Go API usage, see [Contributing](../CONTRIBUTING.md#go-analysis-drivers).

See the [diagnostic and configuration contract](contract.md) for stability,
exit codes and suppression.

## Local suppression

Place a standalone comment immediately above the primary diagnostic in the
same file. Both drivers accept exactly two forms.

```go
//testolint:skip
time.Sleep(interval)

//testolint:skip TESTO027
time.Sleep(interval)
```

The first form hides all testolint reports on the next physical line. The
second hides only TESTO027 there. A blank line consumes the directive.
For a helper, use the [primary report location](contract.md), which may
be the call site or an operation inside the helper.

Use one registered, case-sensitive ID or omit it. Disabled IDs are valid.
Lists, wildcards, trailing reasons and other `//testolint:` directives cause
a positioned analysis error. Put explanations on a separate line above the
directive. Both drivers validate directives when any rule is enabled.
Unused directives are allowed. There is no file or block scope.

## Disabling TESTO027

To disable the sleep check, use `-disable=TESTO027` in the CLI or the following
settings under `linters.settings.custom.testolint` in the plugin configuration.

```yaml
settings:
  disable: [TESTO027]
```

## Header configuration

The shared Go/plugin `style.header` settings are:

```yaml
style:
  header:
    methods: [Title, Titlef, Tags, Owner]
    required: [[Title, Titlef], [Tags]]
    include-before-each: true
```

`methods` defaults to the existing TESTO025 metadata set. `required` defaults
empty; groups combine with AND, alternatives within a group with OR.
Unknown methods, duplicates and empty groups are errors. Required methods must
be recognized. Include-before-each defaults true. These settings do not enable
rules: select TESTO025 and/or TESTO028 independently. CLI accepts the same style object as JSON through `-style-config`.

### Operation symbols

`style.actions` and `style.assertions` accept exact symbols and operation patterns:

```yaml
style:
  actions:
    - package: example.org/client
      receiver: Client
      method: Send
  assertions:
    - package: example.org/check
      function: Equal
```

Choose package/function or package/receiver/method. Receiver is the declared
type name, without a pointer prefix. Import aliases do not change identity.
Duplicate/conflicting classifications and malformed identifiers are rejected.
Actions have no built-in defaults. Assertions primarily include native testo-allure v1.5.0 Requirements/Assertions
methods obtained through t.Require()/t.Assert(), plus the explicit testify
v1.11.1 assert/require API; configured assertions extend that set. Rules remain independently opt-in.

`style.phases.strict` defaults to false; false permits Assert → Action for
TESTO030. Returning to Setup remains invalid.

```sh
testolint -disable-all -enable=TESTO028 \
  -style-config='{"header":{"required":[["Title","Titlef"],["Tags"]]}}' ./...
testolint -enable=TESTO030 -phase-order-strict=false ./...
```

The explicit `-phase-order-strict` flag overrides JSON regardless of argument
order. Both style flags may appear only once. Unknown JSON fields, wrong types,
invalid symbol identities and invalid required groups are rejected. The phase
flag affects only TESTO030; it does not enable it or change other rules.

### Grouped operations

Use `method: "*"` with a declared receiver to classify all its methods.
`function: "*"` classifies package functions; `receiver: "*", method: "*"`
classifies all methods. A package ending in `/...` includes that package and
its descendants; other package paths match exactly. Partial name globs are
unsupported. Patterns are supported in actions, assertions and ignore.

```yaml
style:
  actions:
    - {package: example.org/orders, receiver: Client, method: "*"}
    - {package: example.org/testactions/..., function: "*"}
  ignore:
    - {package: example.org/orders, receiver: Client, method: Close}
```

Exact symbols override patterns. Among patterns, specificity is scored by exact
package (4), exact receiver (2), and exact function/method (1). Overlapping
patterns with equal specificity and different classifications are rejected.
Ignore removes both coverage checks and phase events for the matched operation,
including its local helper body. Computed callees, receivers and arguments are still analyzed because they
execute before the call. This applies equally to local and imported helpers.
Overlapping subtree patterns are checked in both directions: an action matching
`example.org/x/sub/...` conflicts with an assertion matching `example.org/x/...`
at equal specificity, just as the reverse configuration does.
Built-in assertions remain exact classifications unless explicitly overridden.
These settings do not enable any rule.

Relaxed phase ordering is now the default. Set `style.phases.strict: true`
to retain strict AAA ordering. Literal input preparation no longer establishes
a phase: moving construction between a literal and a factory does not change
phase diagnostics. Explicit late Setup remains invalid.
