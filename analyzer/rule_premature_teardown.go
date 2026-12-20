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

// checkPrematureTeardown deliberately starts with a concrete resource contract:
// os.File.Close makes subsequent Read, Write and Stat fail. A single regular
// test, default surrounding hooks and complete tiny bodies establish identity
// and ordering without assuming what arbitrary Close methods or helpers do.
func checkPrematureTeardown(ctx *execution.Context, suite *model.Suite) {
	p := ctx.Pass
	if !model.StandardTestoT(suite.TType) || len(suite.Tests) != 1 || len(suite.Cases) != 0 {
		return
	}
	var after *model.Method
	for _, hook := range suite.Hooks {
		if !model.ValidParallelSignature(hook.Func.Type().(*types.Signature), suite.TType, hook.Func.Name()) {
			return
		}
		if hook.Func.Name() == "AfterEach" {
			after = hook
		} else if hook.Func.Pkg().Path() != model.TestoImportPath {
			return
		}
	}
	test := suite.Tests[0].Method
	if after == nil || !model.IsValidPrefixedName(test.Func.Name(), "Test") ||
		!teardownMethod(suite, test) || !teardownMethod(suite, after) {
		return
	}
	closeCall := discardedCall(after.Decl.Body.List[0])
	field := fileOperationField(p.TypesInfo, closeCall, after, "Close")
	if field == nil || len(closeCall.Args) != 0 {
		return
	}
	run := discardedCall(test.Decl.Body.List[0])
	if run == nil || len(run.Args) != 3 || run.Ellipsis.IsValid() {
		return
	}
	// Resolve only the direct generic Testo function, not local function values.
	fn := (&calls.Facts{}).Function(p.TypesInfo, run.Fun)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != model.TestoImportPath || fn.Name() != "Run" ||
		fn.Type().(*types.Signature).Recv() != nil {
		return
	}
	if !calls.SameObject(p.TypesInfo, run.Args[0], test.Func.Type().(*types.Signature).Params().At(0)) ||
		p.TypesInfo.Types[run.Args[1]].Value == nil {
		return
	}
	child, ok := ast.Unparen(run.Args[2]).(*ast.FuncLit)
	if !ok || len(child.Body.List) != 2 {
		return
	}
	childSig, ok := p.TypesInfo.TypeOf(child).(*types.Signature)
	if !ok || childSig.Params().Len() != 1 || !model.StandardTestoT(childSig.Params().At(0).Type()) {
		return
	}
	parallel := discardedCall(child.Body.List[0])
	if parallel == nil || len(parallel.Args) != 0 {
		return
	}
	sel, ok := ast.Unparen(parallel.Fun).(*ast.SelectorExpr)
	if !ok || !calls.SameObject(p.TypesInfo, sel.X, childSig.Params().At(0)) {
		return
	}
	selection := p.TypesInfo.Selections[sel]
	if selection == nil || selection.Kind() != types.MethodVal || selection.Obj().Pkg() == nil ||
		selection.Obj().Pkg().Path() != model.TestoImportPath || selection.Obj().Name() != "Parallel" {
		return
	}
	use := discardedCall(child.Body.List[1])
	if fileOperationField(p.TypesInfo, use, test, "Read", "Write", "Stat") != field {
		return
	}
	// Arguments must not mutate or replace the field before the operation.
	for _, arg := range use.Args {
		if !literalFileArgument(p.TypesInfo, arg) {
			return
		}
	}
	reporting.Reportf(p, "TESTO020", closeCall.Pos(),
		"AfterEach closes file %q before its parallel subtest uses it; close the file in Cleanup", field.Name())
}

func teardownMethod(suite *model.Suite, method *model.Method) bool {
	if method.Decl == nil || method.Decl.Body == nil || len(method.Decl.Body.List) != 1 {
		return false
	}
	sig := method.Func.Type().(*types.Signature)
	if sig.Recv() == nil || sig.Params().Len() != 1 || !model.ValidParallelSignature(sig, suite.TType, method.Func.Name()) {
		return false
	}
	receiver := sig.Recv().Type()
	if ptr, ok := types.Unalias(receiver).(*types.Pointer); ok {
		receiver = ptr.Elem()
	}
	return types.Identical(receiver, suite.Type)
}

// Only synchronous calls whose results are discarded have no intervening flow
// or assignments to state. In particular, defer/go and named results are unknown.
func discardedCall(stmt ast.Stmt) *ast.CallExpr {
	var expr ast.Expr
	switch stmt := stmt.(type) {
	case *ast.ExprStmt:
		expr = stmt.X
	case *ast.AssignStmt:
		if stmt.Tok != token.ASSIGN || len(stmt.Rhs) != 1 {
			return nil
		}
		for _, lhs := range stmt.Lhs {
			id, ok := lhs.(*ast.Ident)
			if !ok || id.Name != "_" {
				return nil
			}
		}
		expr = stmt.Rhs[0]
	default:
		return nil
	}
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	return call
}

func fileOperationField(info *types.Info, call *ast.CallExpr, method *model.Method, names ...string) *types.Var {
	if call == nil {
		return nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	selection := info.Selections[sel]
	if selection == nil || selection.Kind() != types.MethodVal {
		return nil
	}
	fn := selection.Obj()
	if fn.Pkg() == nil || fn.Pkg().Path() != "os" {
		return nil
	}
	matched := false
	for _, name := range names {
		matched = matched || fn.Name() == name
	}
	if !matched {
		return nil
	}
	field, ok := ast.Unparen(sel.X).(*ast.SelectorExpr)
	if !ok || !calls.SameObject(info, field.X, method.Func.Type().(*types.Signature).Recv()) {
		return nil
	}
	fs := info.Selections[field]
	if fs == nil || fs.Kind() != types.FieldVal || len(fs.Index()) != 1 {
		return nil
	}
	ptr, ok := types.Unalias(info.TypeOf(field)).(*types.Pointer)
	if !ok {
		return nil
	}
	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "os" || named.Obj().Name() != "File" {
		return nil
	}
	object, _ := fs.Obj().(*types.Var)
	return object
}

func literalFileArgument(info *types.Info, expr ast.Expr) bool {
	if info.Types[expr].Value != nil {
		return true
	}
	if id, ok := ast.Unparen(expr).(*ast.Ident); ok {
		return info.ObjectOf(id) == types.Universe.Lookup("nil")
	}
	lit, ok := ast.Unparen(expr).(*ast.CompositeLit)
	if !ok {
		return false
	}
	for _, element := range lit.Elts {
		if info.Types[element].Value == nil {
			return false
		}
	}
	return true
}
