package analyzer

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/model"
)

func checkMissingCaseProvider(p *analysis.Pass, suite *model.Suite) {
	for _, test := range suite.Tests {
		if !test.ValidParams(suite) {
			continue
		}
		for _, param := range test.Params {
			if !ast.IsExported(param.Name) {
				continue // Not settable by Testo; reported by TESTO009.
			}

			if suite.CasesByName[param.Name] != nil {
				continue
			}

			pos := param.Pos
			if !pos.IsValid() {
				pos = test.Method.Pos(suite)
			}
			reportf(p, "TESTO003", pos,
				"parameter %q requires Cases%s",
				param.Name,
				param.Name,
			)
		}
	}
}
