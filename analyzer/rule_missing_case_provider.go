package analyzer

import (
	"go/ast"

	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func checkMissingCaseProvider(ctx *execution.Context, suite *model.Suite) {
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
			reporting.Reportf(ctx.Pass, "TESTO003", pos,
				"parameter %q requires Cases%s",
				param.Name,
				param.Name,
			)
		}
	}
}
