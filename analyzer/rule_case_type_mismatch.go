package analyzer

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func checkCaseTypeMismatch(p *analysis.Pass, suite *model.Suite) {
	for _, test := range suite.Tests {
		if !test.ValidParams(suite) {
			continue
		}
		for _, param := range test.Params {
			if !ast.IsExported(param.Name) {
				continue // Not settable by Testo; reported by TESTO009.
			}

			provider := suite.CasesByName[param.Name]
			if provider == nil {
				continue // TESTO003
			}

			slice, _ := model.CasesSignature(provider.Func.Type())
			if slice == nil {
				continue // TESTO005
			}

			if types.AssignableTo(slice.Elem(), param.Type) {
				continue
			}

			reporting.Reportf(p, "TESTO004", provider.Pos(suite),
				"Cases%s provides %s, but parameter %q expects %s",
				param.Name,
				slice.Elem(),
				param.Name,
				param.Type,
			)
		}
	}
}
