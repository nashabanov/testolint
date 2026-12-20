package analyzer

import (
	"go/ast"

	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func checkEmptyCases(ctx *execution.Context, suite *model.Suite) {
	p := ctx.Pass
	for _, provider := range suite.Cases {
		if !model.IsValidPrefixedName(provider.Func.Name(), "Cases") {
			continue // TESTO008: not a runtime cases provider.
		}
		if slice, _ := model.CasesSignature(provider.Func.Type()); slice == nil {
			continue // TESTO005: avoid secondary diagnostics.
		}
		decl := provider.Decl
		if decl == nil || decl.Body == nil || len(decl.Body.List) != 1 {
			continue
		}
		ret, ok := decl.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			continue
		}
		if execution.EmptySliceExpr(p.TypesInfo, ret.Results[0]) {
			reporting.Reportf(p, "TESTO010", provider.Pos(suite),
				"%s always returns an empty case set", provider.Func.Name())
		}
	}
}
