package reporting

import "github.com/ozontech/testo"

type T = *testo.T

func callbacks(t T) {
	// TESTO018 shares a checker with TESTO019 but is disabled.
	t.Cleanup(func() { testo.Run(t, "cleanup", nil) })

	//testolint:skip TESTO019
	testo.RunTest[T](t, nil)
	//testolint:skip
	testo.RunTest[T](t, nil)
	//testolint:skip TESTO018
	testo.RunTest[T](t, nil) // want "TESTO019: RunTest callback is statically nil"
	testo.RunTest[T](t, nil) // want "TESTO019: RunTest callback is statically nil"
	testo.RunTest(t, func(T) {})
}
