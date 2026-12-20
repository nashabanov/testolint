package execution

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/model"
)

const noExecutions = -1 // A proven empty provider or Cartesian product.

func ValidParallelProviders(suite *model.Suite) bool {
	for _, provider := range suite.Cases {
		if _, problem := model.CasesSignature(provider.Func.Type()); problem != "" || !model.IsValidPrefixedName(provider.Func.Name(), "Cases") {
			return false
		}
	}
	return true
}

// Collection errors invalidate every test in the suite, unlike an unknown
// provider count. Keep these two reasons for excluding analysis separate.
func ValidParallelParameters(suite *model.Suite, test *model.Test) bool {
	if test.Func().Type().(*types.Signature).Params().Len() == 1 {
		return true
	}
	if !test.ValidParams(suite) {
		return false
	}
	for _, param := range test.Params {
		provider := suite.CasesByName[param.Name]
		if !ast.IsExported(param.Name) || provider == nil {
			return false
		}
		slice, _ := model.CasesSignature(provider.Func.Type())
		if slice == nil || !types.AssignableTo(slice.Elem(), param.Type) {
			return false
		}
	}
	return true
}

// Called after collection validation. Cap multiplicity at two, which is
// sufficient to establish a second execution of the same test method.
func testExecutionCount(suite *model.Suite, test *model.Test, sizes map[*model.Method]int) int {
	count := 1
	for _, param := range test.Params {
		size := sizes[suite.CasesByName[param.Name]]
		if size == noExecutions {
			return noExecutions
		}
		if size == 0 {
			count = 0
		}
		if size >= 2 && count != 0 {
			count = 2
		}
	}
	return count
}

// Recognize only a sole return of an unkeyed slice literal of constants.
// Zero means unknown; noExecutions distinguishes a proven empty provider.
func constantProviderSize(p *analysis.Pass, provider *model.Method) int {
	if provider.Decl == nil || provider.Decl.Body == nil || len(provider.Decl.Body.List) != 1 {
		return 0
	}
	ret, ok := provider.Decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return 0
	}
	if EmptySliceExpr(p.TypesInfo, ret.Results[0]) {
		return noExecutions
	}
	lit, ok := ast.Unparen(ret.Results[0]).(*ast.CompositeLit)
	if !ok {
		return 0
	}
	for _, element := range lit.Elts {
		// Constants have no helper calls or side effects during collection.
		if p.TypesInfo.Types[element].Value == nil {
			return 0
		}
	}
	return len(lit.Elts)
}

// Keep empty-case diagnostics and lifecycle multiplicity in agreement. Unknown
// capacities may execute arbitrary code or panic, so only constants qualify.
func EmptySliceExpr(info *types.Info, expression ast.Expr) bool {
	switch expr := ast.Unparen(expression).(type) {
	case *ast.Ident:
		return info.ObjectOf(expr) == types.Universe.Lookup("nil")
	case *ast.CompositeLit:
		t := info.TypeOf(expr)
		return len(expr.Elts) == 0 && t != nil && model.IsSliceType(t)
	case *ast.CallExpr:
		if len(expr.Args) < 2 || len(expr.Args) > 3 || expr.Ellipsis.IsValid() ||
			!calls.SameObject(info, expr.Fun, types.Universe.Lookup("make")) {
			return false
		}
		t := info.TypeOf(expr)
		length := info.Types[expr.Args[1]].Value
		if t == nil || !model.IsSliceType(t) || length == nil || constant.Sign(length) != 0 {
			return false
		}
		if len(expr.Args) == 3 {
			capacity := info.Types[expr.Args[2]].Value
			return capacity != nil && constant.Sign(capacity) >= 0
		}
		return true
	}
	return false
}
