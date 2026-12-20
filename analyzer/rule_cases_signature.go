package analyzer

import (
	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/model"
)

func checkCasesSignature(p *analysis.Pass, suite *model.Suite) {
	for _, cases := range suite.Cases {
		if _, problem := model.CasesSignature(cases.Func.Type()); problem != "" {
			reportf(p, "TESTO005", cases.Pos(suite),
				"%s", problem)
		}
	}
}
