package no_sleep

import (
	"github.com/ozontech/testo"
	clock "time"
)

func (s S) TestChain(t *testo.T) { _ = func() { s.left(); right() } }
func (S) left()                  { middle() }
func right()                     { middle() }
func middle()                    { leaf() }
func leaf()                      { middle(); clock.Sleep(0) } // want "TESTO027"
func dormant()                   { clock.Sleep(0) }
func (Other) Sleep(int)          {}
func (S) TestClean(t *testo.T)   { Other{}.Sleep(0) }

func poll() {
	//testolint:skip TESTO027
	clock.Sleep(0)
}
func (S) TestPoll(t *testo.T) {
	poll()
	poll()
	//testolint:skip TESTO032
	clock.Sleep(0) // want "TESTO027"
	//testolint:skip TESTO027

	clock.Sleep(0) // want "TESTO027"
	clock.Sleep(   // want "TESTO027"
		//testolint:skip TESTO027
		0,
	)
	//testolint:skip TESTO027
	clock.Sleep(0)
	clock.Sleep(0) // want "TESTO027"
}
