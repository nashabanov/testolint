package parallel

import (
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/reporting"
)

func CheckSharedFixtureCleanup(ctx *execution.Context, model *execution.ParallelModel) {
	for _, read := range model.SharedReads {
		// Stored test contexts are reported by TESTO016, including in Cleanup.
		if read.StoresContext || !read.Event.InCleanup {
			continue
		}
		reporting.Reportf(ctx.Pass, "TESTO015", read.Event.Pos,
			"Cleanup reads shared field %q after another execution can replace it; capture a local value",
			read.Event.Field.Name())
	}
}
