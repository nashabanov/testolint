package fatal_async

import (
	"github.com/ozontech/testo"
	a "github.com/ozontech/testo-allure"
)

type T = *testo.T
type Suite struct{ testo.Suite[T] }
type Other struct{}

func (Other) Fatal(...any) {}
func end(t T)              { t.Fatal("failed") }
func mid(n int, t T)       { end(t) }
func outer(t T)            { mid(0, t) }
func arg(t T) int          { t.FailNow(); return 0 }
func noop(int)             {}
func (Suite) TestCalls(t T) {
	outer(t)
	go outer(t)                        // want "TESTO032.*Fatal"
	go t.Fatalf("failed")              // want "TESTO032.*Fatalf"
	go func() { defer t.SkipNow() }()  // want "TESTO032.*SkipNow"
	go func(x T) { x.Skip("skip") }(t) // want "TESTO032.*Skip"
	go (*testo.T).Skipf(t, "skip")     // want "TESTO032.*Skipf"
	go t.FailNow()                     // want "TESTO032.*FailNow"
	go noop(arg(t))
	go t.Error("safe")
	go Other{}.Fatal()
	_ = func() { go t.Fatal("never") }
	go outer(new(testo.T))
}
func (Suite) TestCallbacks(t T) {
	go func() {
		testo.Run(t, "nested", func(child T) {
			child.Fatal("allowed")
			go end(child) // want "TESTO032"
		})
		t.Cleanup(func() {
			t.Fatal("cleanup")
			go end(t) // want "TESTO032"
		})
		a.Step(t, "step", func(child T) {
			child.Fatal("step")
			go end(child) // want "TESTO032"
		})
	}()
}

type Context struct{ *testo.T }
type Custom struct{ testo.Suite[Context] }

func (c Context) stop() { c.Fatal("promoted") }
func (Custom) TestReceiver(t Context) {
	t.stop()
	go t.stop() // want "TESTO032"
}

func callbacks() {
	_ = testo.Test(func(t T) { go end(t) })
	testo.Test(func(t T) {
		go end(t) // want "TESTO032"
	})(nil)
}
