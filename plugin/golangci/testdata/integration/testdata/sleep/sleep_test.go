package sleep

import (
	"github.com/ozontech/testo"
	"testing"
	"time"
)

type Suite struct{ testo.Suite[*testo.T] }

func (Suite) TestSleep(t *testo.T) { time.Sleep(0) }
func (Suite) TestValid(t *testo.T) {}

func (Suite) Testfoo(t *testo.T) { time.Sleep(0) }

func TestMalformedName(t *testing.T) { testo.RunSuite(t, &Suite{}) }

func (Suite) TestPoll(t *testo.T) { poll() }
func poll() {
	//testolint:skip TESTO027
	time.Sleep(0)
	//testolint:skip
	time.Sleep(0)
}
