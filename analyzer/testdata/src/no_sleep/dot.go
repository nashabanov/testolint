package no_sleep

import (
	"github.com/ozontech/testo"
	. "time"
)

func (S) TestDot(*testo.T) { viaDot() }
func viaDot()              { Sleep(0) } // want "TESTO027"
