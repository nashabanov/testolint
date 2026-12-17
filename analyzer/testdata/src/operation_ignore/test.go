package operation_ignore

import (
	"github.com/ozontech/testo"
	a "github.com/ozontech/testo-allure"
	"operation_ignore/remote"
)

type Context struct{ *a.PluginAllure }
type T = *Context
type Suite struct{ testo.Suite[T] }

func action() int { return 1 }
func verify()     {}
func ignored(int) { action(); verify() }
func helper()     { ignored(0) }
func uncovered()  { action() }
func (*Suite) TestIgnored(t T) {
	a.Step(t, "assert", func(t T) { verify() })
	ignored(0)
	remote.Ignored()
	helper()
}
func (*Suite) TestArgument(t T) {
	ignored(action()) // want "TESTO029"
}
func (*Suite) TestArgumentPhase(t T) {
	a.Step(t, "assert", func(t T) { verify() })
	a.Step(t, "argument", func(t T) {
		ignored(action()) // want "TESTO030"
	})
}
func (*Suite) TestUncovered(t T) {
	uncovered()     // want "TESTO029"
	remote.Action() // want "TESTO029"
}

func outer() { inner() }
func inner() { ignored(action()) }
func (*Suite) TestNestedArgument(t T) {
	a.Step(t, "assert", func(t T) { verify() })
	outer() // want "TESTO029"
}

func (*Suite) TestReportOnly(t T) {
	//testolint:skip TESTO031
	verify()
	action() // want "TESTO029" "TESTO030"
}
func related() {
	//testolint:skip TESTO029
	action()
}
func (*Suite) TestRelated(t T) {
	related() // want "TESTO029"
}

func (*Suite) TestSkipAll(t T) {
	//testolint:skip
	verify()
	//testolint:skip
	action()
}
func (*Suite) TestSkipOne(t T) {
	//testolint:skip
	verify()
	//testolint:skip TESTO029
	action() // want "TESTO030"
}
