package allure

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/registry"
	"github.com/nashabanov/testolint/internal/reporting"
)

func allureContext(t types.Type) bool {
	methods := types.NewMethodSet(t)
	for i := 0; i < methods.Len(); i++ {
		fn := methods.At(i).Obj()
		if fn.Name() == "unwrapAllure" && fn.Pkg() != nil && fn.Pkg().Path() == model.AllureImportPath {
			return true
		}
	}
	return false
}

func validStyleTest(s *model.Suite, test *model.Test) bool {
	sig := test.Func().Type().(*types.Signature)
	return test.Method.Decl != nil && test.Method.Decl.Body != nil &&
		model.IsValidPrefixedName(test.Func().Name(), "Test") && sig.Results().Len() == 0 &&
		sig.Params().Len() >= 1 && sig.Params().Len() <= 2 &&
		types.Identical(sig.Params().At(0).Type(), s.TType) &&
		(sig.Params().Len() == 1 || model.IsStructType(sig.Params().At(1).Type()))
}

func RequiredHeader(config Config, _ registry.Selection) execution.SuiteCheck {
	return execution.SuiteRule(func(ctx *execution.Context, s *model.Suite) {
		checkRequiredHeaderWithConfig(ctx.Pass, s, config.Header)
	})
}

func checkRequiredHeaderWithConfig(p *analysis.Pass, s *model.Suite, config HeaderConfig) {
	if len(config.Required) == 0 || !allureContext(s.TType) {
		return
	}
	inherited := map[string]bool{}
	possible := map[string]bool{}
	unknown := false
	if config.IncludeBeforeEach == nil || *config.IncludeBeforeEach {
		for _, hook := range s.Hooks {
			if hook.Func.Name() != "BeforeEach" {
				continue
			}
			sig := hook.Func.Type().(*types.Signature)
			if hook.Func.Pkg() != nil && hook.Func.Pkg().Path() == model.TestoImportPath && model.IsTestoSuiteType(sig.Recv().Type()) {
				continue
			}
			if hook.Decl == nil || hook.Decl.Body == nil || sig.Params().Len() != 1 || sig.Results().Len() != 0 || !types.Identical(sig.Params().At(0).Type(), s.TType) {
				unknown = true
				break
			}
			unknown = collectHeader(p, hook.Decl.Body, hook.Func.Origin().Type().(*types.Signature).Params().At(0), config, inherited, possible)
		}
	}
	for _, test := range s.Tests {
		if !validStyleTest(s, test) {
			continue
		}
		found := map[string]bool{}
		uncertain := map[string]bool{}
		for name := range possible {
			uncertain[name] = true
		}
		for name := range inherited {
			found[name] = true
		}
		sig := test.Func().Origin().Type().(*types.Signature)
		localUnknown := collectHeader(p, test.Method.Decl.Body, sig.Params().At(0), config, found, uncertain)
		if unknown || localUnknown {
			continue
		}
		var missing []string
		for _, group := range config.Required {
			present := false
			for _, name := range group {
				present = present || found[name] || uncertain[name]
			}
			if !present {
				missing = append(missing, strings.Join(group, " or "))
			}
		}
		if len(missing) > 0 {
			reporting.Reportf(p, "TESTO028", test.Func().Pos(), "missing required test metadata: %s", strings.Join(missing, ", "))
		}
	}
}

// Only unconditional direct metadata calls prove presence. Control flow and
// calls receiving the context may contribute metadata, but are unknown here.
// Merely creating a function literal does not execute its body.
func collectHeader(p *analysis.Pass, body *ast.BlockStmt, context types.Object, config HeaderConfig, found, uncertain map[string]bool) bool {
	unknown := headerContextEscapes(p, body, context)
	for _, stmt := range body.List {
		if metadataStatementWithHeader(p, stmt, context, config) {
			call := statementCall(stmt)
			sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			fn := p.TypesInfo.Selections[sel].Obj()
			if fn.Pkg().Path() == model.AllureImportPath {
				found[fn.Name()] = true
			}
			continue
		}
		switch stmt.(type) {
		case *ast.IfStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SelectStmt:
			// Traverse lexical blocks only to learn possible metadata, never
			// to establish that any branch executes. Opaque context use keeps
			// the entire contribution unknown.
			ast.Inspect(stmt, func(n ast.Node) bool {
				if _, ok := n.(*ast.FuncLit); ok {
					return false
				}
				if block, ok := n.(*ast.BlockStmt); ok {
					if collectHeader(p, block, context, config, uncertain, uncertain) {
						unknown = true
					}
					return false
				}
				return true
			})
			continue
		case *ast.BranchStmt, *ast.ReturnStmt, *ast.LabeledStmt:
			return true
		}

	}
	return unknown
}

// A context reference outside a direct known method receiver can escape via
// aliases, method values or composite expressions. Do not infer absence then.
// Function literals remain excluded: merely creating one does not execute it.
func headerContextEscapes(p *analysis.Pass, node ast.Node, context types.Object) bool {
	allowed := map[ast.Node]bool{}
	unknown := false
	ast.Inspect(node, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok {
			if transparentStep(p.TypesInfo, call, context) {
				allowed[ast.Unparen(call.Args[0])] = true
			}
			if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && calls.SameObject(p.TypesInfo, sel.X, context) {
				fn := p.TypesInfo.ObjectOf(sel.Sel)
				if fn != nil && fn.Pkg() != nil && (fn.Pkg().Path() == model.AllureImportPath || fn.Pkg().Path() == model.TestoImportPath) {
					allowed[ast.Unparen(sel.X)] = true
				}
			}
		}
		if ident, ok := n.(*ast.Ident); ok && p.TypesInfo.ObjectOf(ident) == context && !allowed[ident] {
			unknown = true
		}
		return true
	})
	return unknown
}

// Only exempt the specific parent argument. Other arguments (including
// options) are still checked for escapes by headerContextEscapes.
func transparentStep(info *types.Info, call *ast.CallExpr, parent types.Object) bool {
	if len(call.Args) < 3 || !calls.SameObject(info, call.Args[0], parent) {
		return false
	}
	if calls.SymbolOf(calls.DirectFunction(info, call.Fun)) != (calls.Symbol{Package: model.AllureImportPath, Function: "Step"}) {
		return false
	}
	callback, ok := ast.Unparen(call.Args[2]).(*ast.FuncLit)
	if !ok {
		return false
	}
	for node := range ast.Preorder(callback.Body) {
		if id, ok := node.(*ast.Ident); ok && info.Uses[id] == parent {
			return false
		}
	}
	return true
}
