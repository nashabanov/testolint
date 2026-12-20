package suite

import (
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func CheckCasesSignature(ctx *execution.Context, suite *model.Suite) {
	for _, cases := range suite.Cases {
		if _, problem := model.CasesSignature(cases.Func.Type()); problem != "" {
			reporting.Reportf(ctx.Pass, "TESTO005", cases.Pos(suite),
				"%s", problem)
		}
	}
}
