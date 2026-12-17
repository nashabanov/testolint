# TESTO027: no-sleep

policy; enabled by default.

Avoid time.Sleep in Testo tests and hooks; use polling or condition-based waiting.

Violation with imports `time` and `github.com/ozontech/testo`

```go
type Suite struct{ testo.Suite[*testo.T] }
func (Suite) TestWait(t *testo.T) { wait() }
func wait() { pause() }
func pause() { time.Sleep(time.Second) } // TESTO027
```

Valid: wait for an explicit completion signal with a timeout. In this fragment,
`done` is a channel closed by the operation when it finishes; `t` is the Testo context.

```go
select {
case <-done:
    // The operation completed; check its result.
case <-time.After(time.Second):
    t.Fatal("operation did not complete within one second")
}
```

When no completion signal is available, poll the expected condition with a
bounded timeout instead of assuming a fixed sleep is long enough.

TESTO027 checks local valid Testo tests, lifecycle hooks and literal callbacks to
`testo.Run`, `testo.RunTest` and `testo.Test`, including nested functions. It
recognizes direct standard-library `time.Sleep` calls, including renamed and dot
imports. Direct local helper chains are followed even without a context parameter,
including go, defer and uninvoked nested closures. The first path is related
to one report per Sleep. Providers as independent roots, imported bodies and function-variable calls
are outside its scope. No automatic replacement is offered.

Malformed test names (such as `Testfoo`) are handled by TESTO007 and do not
produce TESTO027, even when TESTO007 is disabled. Invalid test/hook signatures
are also excluded from this check.

Disable with `-disable=TESTO027` or plugin
`settings: {disable: [TESTO027]}`. This is policy, not proof of a runtime failure.

For [local suppression](../configuration.md#local-suppression), target
the actual Sleep call, once for all callers. This valid replacement for
`pause` above keeps other rules active on the same line.

```go
func pause() {
    //testolint:skip TESTO027
    time.Sleep(time.Second)
}
```

Use `//testolint:skip` without an ID to suppress all rules on that line.

[Rule index](../rules.md) · [Configuration](../configuration.md) · [Shared scope](../analysis-scope.md)
