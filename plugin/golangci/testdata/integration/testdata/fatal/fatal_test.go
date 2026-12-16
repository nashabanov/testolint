package fatal

import "github.com/ozontech/testo"

type Suite struct{ testo.Suite[*testo.T] }

func end(t *testo.T) { t.Fatal("failed") }
func (Suite) TestCalls(t *testo.T) {
	end(t)
	go end(t)
	testo.Run(t, "child", func(child *testo.T) { child.SkipNow() })
}
