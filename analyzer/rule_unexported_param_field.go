package analyzer

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/model"
)

func checkUnexportedParamField(p *analysis.Pass, suite *model.Suite) {
	for _, test := range suite.Tests {
		if !test.ValidParams(suite) {
			continue
		}
		for _, param := range test.Params {
			if ast.IsExported(param.Name) {
				continue
			}

			pos := param.Pos
			if !pos.IsValid() {
				pos = test.Method.Pos(suite)
			}
			reportf(p, "TESTO009", pos,
				"parameter field %q must be exported",
				param.Name,
			)
		}
	}
}
