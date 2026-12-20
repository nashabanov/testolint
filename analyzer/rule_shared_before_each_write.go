package analyzer

import (
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/reporting"
)

func checkSharedBeforeEachWrite(ctx *execution.Context, model *execution.ParallelModel) {
	for _, read := range model.SharedReads {
		// TESTO016 owns context stores; TESTO015 owns cleanup hazards for this
		// field, including suppression of ordinary reads with the same cause.
		if read.StoresContext || read.Event.InCleanup || read.AlsoReadInCleanup {
			continue
		}
		reporting.Reportf(ctx.Pass, "TESTO014", read.Event.Pos,
			"shared BeforeEach field %q can be overwritten before parallel use; capture a local value",
			read.Event.Field.Name())
	}
}
