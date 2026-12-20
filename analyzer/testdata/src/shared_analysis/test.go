package shared_analysis

import (
	"time"

	"github.com/ozontech/testo"
	a "github.com/ozontech/testo-allure"
)

type Context struct{ *a.PluginAllure }
type T = *Context
type First struct{ testo.Suite[T] }
type Second struct{ testo.Suite[T] }

func action() {}
func verify() {}

func shared(t T) {
	time.Sleep(0) // want "TESTO027"
	action()
	verify()
	t.Fatal("failed")
}

func (First) TestDirect(t T) {
	shared(t)                      // want "TESTO029.*helper" "TESTO031.*helper"
	a.Setup(t, "late", func(T) {}) // want "TESTO030"
	go shared(t)                   // want "TESTO032.*Fatal"
}

func (*Second) TestCovered(t T) {
	a.Step(t, "covered", func(t T) { shared(t) })
}

func (*Second) TestValid(t T) {
	a.Step(t, "action", func(T) { action() })
	a.Step(t, "verify", func(T) { verify() })
}
