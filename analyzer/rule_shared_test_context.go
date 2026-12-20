package analyzer

import (
	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/reporting"
)

func checkSharedTestContext(p *analysis.Pass, model *parallelModel) {
	for _, read := range model.sharedReads {
		if read.storesContext {
			reporting.Reportf(p, "TESTO016", read.event.pos,
				"shared field %q can refer to another test's context",
				read.event.field.Name())
		}
	}
}
