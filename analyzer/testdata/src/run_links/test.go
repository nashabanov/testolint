package run_links

import "github.com/ozontech/testo"

type Value struct{ testo.Suite[*testo.T] }
type Alias = Value

func (Value) TestOK(*testo.T) {}

type Pointer struct {
	testo.Suite[*testo.T]
	value *int
}
type PointerAlias = *Pointer

func (s *Pointer) BeforeEach(*testo.T)                       { s.value = new(int) }
func (*Pointer) TestValue(t *testo.T, p struct{ Value int }) {}
func (s *Pointer) CasesValue() []int {
	return []int{*s.value} // want "TESTO023:.*value.*BeforeEach"
}

type Generic[T any] struct{ testo.Suite[*testo.T] }

func (Generic[T]) TestOK(*testo.T) {}

func run(t *testo.T) {
	testo.RunSuite(t, Alias{})                                 // want "TESTO_RUN_LINK: Value"
	testo.RunSubSuite(t, &Alias{})                             // want "TESTO_RUN_LINK: Value"
	testo.RunSuite(t, &Pointer{})                              // want "TESTO_RUN_LINK: Pointer"
	testo.RunSuite(t, PointerAlias(&Pointer{value: new(int)})) // want "TESTO_RUN_LINK: Pointer"

	// Generic declarations and imported types have no local suite model.
	testo.RunSuite(t, Generic[int]{})          // want "TESTO_RUN_LINK: unlinked"
	testo.RunSuite(t, testo.Suite[*testo.T]{}) // want "TESTO_RUN_LINK: unlinked"
}
