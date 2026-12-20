package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

// A fresh zero-initialized suite and default BeforeAll establish the field's
// initial state without guessing about constructors or previous executions.
func checkProviderBeforeEachDependency(ctx *execution.Context, call *model.Run) {
	p := ctx.Pass
	suite := call.Suite
	if suite == nil || !model.StandardTestoT(suite.TType) || len(call.Call.Args) != 2 || len(suite.Cases) != 1 || !execution.ValidParallelProviders(suite) {
		return
	}
	address, ok := ast.Unparen(call.SuiteExpr).(*ast.UnaryExpr)
	if !ok || address.Op != token.AND {
		return
	}
	literal, ok := ast.Unparen(address.X).(*ast.CompositeLit)
	if !ok || len(literal.Elts) != 0 || !types.Identical(p.TypesInfo.TypeOf(literal), suite.Type) {
		return
	}
	var before *model.Method
	for _, hook := range suite.Hooks {
		sig := hook.Func.Type().(*types.Signature)
		if !model.ValidParallelSignature(sig, suite.TType, hook.Func.Name()) {
			return
		}
		switch hook.Func.Name() {
		case "BeforeAll":
			if !model.IsTestoSuiteType(sig.Recv().Type()) || !zeroSafeHookPath(suite, hook.Func.Name()) {
				return
			}
		case "BeforeEach":
			before = hook
		}
	}
	if before == nil || !directPointerMethod(before, suite) || len(before.Decl.Body.List) != 1 {
		return
	}
	assignment, ok := before.Decl.Body.List[0].(*ast.AssignStmt)
	if !ok || assignment.Tok != token.ASSIGN || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 {
		return
	}
	field := receiverPointerField(p.TypesInfo, assignment.Lhs[0], before)
	allocation, ok := ast.Unparen(assignment.Rhs[0]).(*ast.CallExpr)
	if field == nil || !ok || len(allocation.Args) != 1 || !calls.SameObject(p.TypesInfo, allocation.Fun, types.Universe.Lookup("new")) {
		return
	}
	used := make(map[*model.Method]bool)
	for _, test := range suite.Tests {
		if !model.ValidParallelSignature(test.Func().Type().(*types.Signature), suite.TType, test.Func().Name()) || !execution.ValidParallelParameters(suite, test) {
			return
		}
		for _, param := range test.Params {
			used[suite.CasesByName[param.Name]] = true
		}
	}
	// Follow declaration/method-set order; map iteration must not order reports.
	for _, provider := range suite.Cases {
		if !used[provider] || !directPointerMethod(provider, suite) || len(provider.Decl.Body.List) != 1 {
			continue
		}
		ret, ok := provider.Decl.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			continue
		}
		cases, ok := ast.Unparen(ret.Results[0]).(*ast.CompositeLit)
		if !ok || len(cases.Elts) != 1 {
			continue
		}
		read, ok := ast.Unparen(cases.Elts[0]).(*ast.StarExpr)
		if ok && receiverPointerField(p.TypesInfo, read.X, provider) == field {
			reporting.Reportf(p, "TESTO023", read.Pos(),
				"provider dereferences nil field %q before BeforeEach initializes it; initialize it before collection, for example in BeforeAll", field.Name())
		}
	}
}

// Invoking an inherited value hook through a nil embedded pointer can panic
// before collection. A fresh literal establishes only value embedding paths.
func zeroSafeHookPath(suite *model.Suite, name string) bool {
	selection := suite.MethodSet.Lookup(nil, name)
	if selection == nil {
		return false
	}
	t := types.Type(suite.Type)
	path := selection.Index()
	for _, index := range path[:len(path)-1] {
		st, ok := t.Underlying().(*types.Struct)
		if !ok {
			return false
		}
		t = types.Unalias(st.Field(index).Type())
		if _, pointer := t.Underlying().(*types.Pointer); pointer {
			return false
		}
	}
	return true
}

func directPointerMethod(method *model.Method, suite *model.Suite) bool {
	if method.Decl == nil || method.Decl.Body == nil {
		return false
	}
	sig := method.Func.Type().(*types.Signature)
	ptr, ok := types.Unalias(sig.Recv().Type()).(*types.Pointer)
	return ok && types.Identical(types.Unalias(ptr.Elem()), suite.Type)
}

func receiverPointerField(info *types.Info, expr ast.Expr, method *model.Method) *types.Var {
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok || !calls.SameObject(info, sel.X, method.Func.Type().(*types.Signature).Recv()) {
		return nil
	}
	selection := info.Selections[sel]
	if selection == nil || selection.Kind() != types.FieldVal || len(selection.Index()) != 1 {
		return nil
	}
	field, ok := selection.Obj().(*types.Var)
	if !ok {
		return nil
	}
	if _, ok := types.Unalias(field.Type()).Underlying().(*types.Pointer); !ok {
		return nil
	}
	return field
}
