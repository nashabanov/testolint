# TESTO032: fatal-in-goroutine

Correctness, disabled by default. Select with `-enable=TESTO032` or plugin
`enable: [TESTO032]`. No additional settings or automatic fix.

[Testo 1.8.0](https://github.com/ozontech/testo/blob/v1.8.0/t.go) and
[Testo 1.9.0](https://github.com/ozontech/testo/blob/v1.9.0/t.go) require
FailNow and SkipNow to run in the test goroutine. Fatal, Fatalf, Skip and
Skipf also terminate the calling goroutine. Error does not.

Violation with `import "github.com/ozontech/testo"`

```go
type Suite struct{ testo.Suite[*testo.T] }
func stop(t *testo.T) { t.Fatal("failed") }
func (Suite) TestWorker(t *testo.T) {
    go stop(t) // TESTO032
}
```

Valid with the same definitions

```go
func (Suite) TestChild(t *testo.T) {
    testo.Run(t, "child", func(child *testo.T) { stop(child) })
}
```

The primary location is the explicit go statement. Related locations trace
the first confirmed helper path and terminating method. Evaluation of the
callee and arguments stays in the caller. Direct calls, including deferred
calls and immediately invoked literals, retain the current goroutine.

Analysis starts at valid suite tests and hooks. It also starts at literal
callbacks to `testo.Run` and `testo.RunTest` in named functions or methods,
and at literal `testo.Test` callbacks when the adapter is invoked immediately
or passed directly to `testing.T.Run`. Storing an adapter does not establish
execution.

Inside a function literal, a runner call is checked only if the walker
reaches that literal through a supported call. For example, the following
test uses the standard `testing` package and the `stop` helper above.
The outer `testing.T.Run` callback is outside the traversal, so TESTO032
misses the unsafe call inside it.

```go
func TestNested(t *testing.T) {
    t.Run("wrapper", func(t *testing.T) {
        testo.RunTest(t, func(child *testo.T) {
            go stop(child) // Unsafe, outside TESTO032 coverage
        })
    })
}
```

Literal runner callbacks, including
[Allure Step](https://github.com/ozontech/testo-allure/blob/v1.5.0/step.go),
Setup, TearDown and Cleanup callbacks start outside user async mode.
A fresh go inside them is checked. General parent misuse inside a child,
internal Step failure propagation and runtime overrides are outside scope.

Context identity follows direct parameters, captures and receivers through
local calls. Computed context values, arbitrary callbacks, interface dispatch,
imported bodies and stored function values are unknown. The walker stops at
cycles, 32 helper edges or 4096 local expansions per root. Independent
confirmed reports remain. Third-party assertions are outside scope.

For [local suppression](../configuration.md#local-suppression), target
the go statement.

[Rule index](../rules.md)
