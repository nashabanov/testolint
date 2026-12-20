package parallel

import (
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/reporting"
)

func CheckSharedTestContext(ctx *execution.Context, model *execution.ParallelModel) {
	for _, read := range model.SharedReads {
		if read.StoresContext {
			reporting.Reportf(ctx.Pass, "TESTO016", read.Event.Pos,
				"shared field %q can refer to another test's context",
				read.Event.Field.Name())
		}
	}
}
