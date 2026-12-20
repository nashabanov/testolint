package analyzer

import (
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/reporting"
)

func checkDuplicateParallelLifecycle(ctx *execution.Context, model *execution.ParallelModel) {
	for _, path := range model.Paths {
		// Only this test must have an established execution. Sibling case
		// counts do not affect the identity of its lifecycle context.
		if path.Executions <= 0 {
			continue
		}
		seen := false
		for _, event := range path.Events {
			if event.Kind != execution.ParallelCall {
				continue
			}
			if seen {
				reporting.Reportf(ctx.Pass, "TESTO017", event.Pos,
					"Parallel called again on the same test context across lifecycle/test bodies")
			}
			seen = true
		}
	}
}
