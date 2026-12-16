# TESTO029: unreported-action

style; disabled by default.

Wrap configured actions in an Allure Step or Setup. Enable TESTO029 and declare
actions in `style.actions`; no actions are classified by default.

Examples use `Suite` embedding `testo.Suite[T]`, a custom context `T` embedding
`*testo.T` and `*allure.PluginAllure`, and import `allure "github.com/ozontech/testo-allure"`.
Local `action() Client` is configured as an action; `Client.Read()` is unclassified:

```yaml
style:
  actions:
    - {package: example.org/orders, function: action}
```

Violation (in package `example.org/orders`):

```go
func (*Suite) TestOrder(t T) {
    action().Read() // TESTO029: action executes while evaluating the receiver
}
```

Valid:

```go
func (*Suite) TestOrder(t T) {
    allure.Step(t, "Order", func(t T) { action().Read() })
}
```

With the same imports and configuration, only the uncovered call is a violation.

```go
func outer(t T) { inner(t) }
func inner(t T) { action().Read() }
func (*Suite) TestChain(t T) {
    outer(t) // TESTO029
    allure.Step(t, "Covered", func(t T) { outer(t) }) // Valid
}
```

Intermediate calls and the operation appear as related locations. Unknown
targets and truncated paths leave independent results intact.

## Analysis boundaries

Valid local Allure tests are checked. Direct local helper chains (up to 32 edges) are followed;
helper violations point to the test's callsite with the operation as a related
location. Cover the call in the test or the operation inside the helper.
Computed callees and receivers are inspected before arguments.

Configured symbols work without source bodies. `style.ignore` excludes the
matched operation and its helper body, but evaluated receivers and arguments
are still checked. Unknown operations are not assumed pure. Arbitrary closures,
async/deferred calls and TearDown bodies are excluded. No automatic fix is offered.

For [local suppression](../configuration.md#local-suppression), target
the outer helper call or direct action.

[Rule index](../rules.md) · [Configuration](../configuration.md#operation-symbols) · [Shared scope](../analysis-scope.md#optional-test-structure-checks)
