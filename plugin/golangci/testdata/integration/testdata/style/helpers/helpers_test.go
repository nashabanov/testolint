package helpers

import (
	"github.com/ozontech/testo"
	allure "github.com/ozontech/testo-allure"
)

// Synthetic diagnostics only. No test runner invokes these methods.
type T struct {
	*testo.T
	*allure.PluginAllure
}
type Suite struct{ testo.Suite[T] }

func action()    {}
func leaf(t T)   { action(); t.Require().Equal(1, 1) }
func middle(t T) { leaf(t) }
func outer(t T)  { middle(t) }
func stop(t T)   { t.Fatal("failed") }

func (Suite) TestHelpers(t T) {
	t.Title("parent")
	outer(t)
}
func (Suite) TestStep(t T) {
	allure.Step(t, "child", func(child T) {
		child.Title("child")
		outer(child)
		child.Fatal("child-owned")
		go stop(child)
	})
}
