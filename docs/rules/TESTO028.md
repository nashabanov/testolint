# TESTO028: required-test-header

style; disabled by default.

Require configured Allure metadata in tests, optionally supplied by BeforeEach.
Enable TESTO028 and set `style.header.required`, for example
`[[Title, Titlef], [Tags]]`: every group is required, with alternatives inside it.
No metadata is required by default; `include-before-each` defaults to true.

Examples use `Suite` embedding `testo.Suite[T]` and a custom context `T` embedding
`*testo.T` and `*allure.PluginAllure` from `github.com/ozontech/testo-allure`.

Violation:

```go
func (*Suite) TestOrder(t T) { // TESTO028: missing Tags
    t.Title("Order")
}
```

Valid (alternative suite definition):

```go
func (*Suite) BeforeEach(t T) { t.Tags("smoke") }
func (*Suite) TestOrder(t T) { t.Titlef("%s", "Order") }
```

## Analysis boundaries

Valid local Allure tests and their effective BeforeEach are checked, including
local generic promoted methods. Shadowing follows Go method sets. Set
`include-before-each: false` to require metadata in each test itself.

Only direct calls on the original context prove presence. Conditional metadata
makes the corresponding methods uncertain; independently missing groups are
still reported. Unavailable hooks, context aliases, stored method values and
opaque calls receiving the context suppress unproven absence. Uninvoked
closures contribute nothing. No automatic fix is offered.

A direct `allure.Step` with a literal callback keeps the parent check active.
The child parameter is a different object even if it has the same name.
A callback referencing the parent (even a read) or a nonliteral callback
leaves the result unknown. Metadata is not inferred through helpers.

The following examples use the required groups above and import
`allure "github.com/ozontech/testo-allure"`. Assume a fresh suite without
the custom `BeforeEach` shown earlier, so the parent must supply both groups.

```go
func (*Suite) TestChild(t T) { // TESTO028 missing parent Title and Tags
    allure.Step(t, "work", func(t T) { t.Title("child"); t.Tags("child") })
}
func (*Suite) TestParent(t T) { // Valid
    t.Title("parent")
    t.Tags("smoke")
    allure.Step(t, "work", func(child T) {})
}
```

For [local suppression](../configuration.md#local-suppression), target
the test method name.

[Rule index](../rules.md) · [Configuration](../configuration.md#header-configuration) · [Shared scope](../analysis-scope.md#optional-test-structure-checks)
