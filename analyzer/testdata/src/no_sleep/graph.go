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
	//testolint:ignore-next-line TESTO027 bounded polling interval
	clock.Sleep(0)
}
func (S) TestPoll(t *testo.T) {
	poll()
	poll()
	//testolint:ignore-next-line TESTO032 disabled ID
	clock.Sleep(0) // want "TESTO027"
	//testolint:ignore-next-line TESTO027 blank line

	clock.Sleep(0) // want "TESTO027"
	clock.Sleep(   // want "TESTO027"
		//testolint:ignore-next-line TESTO027 argument only
		0,
	)
	//testolint:ignore-next-line TESTO027 one line
	clock.Sleep(0)
}
