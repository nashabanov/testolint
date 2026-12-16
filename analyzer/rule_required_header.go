package analyzer

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func allureContext(t types.Type) bool {
	methods := types.NewMethodSet(t)
	for i := 0; i < methods.Len(); i++ {
		fn := methods.At(i).Obj()
		if fn.Name() == "unwrapAllure" && fn.Pkg() != nil && fn.Pkg().Path() == allureImportPath {
			return true
		}
	}
	return false
}

func validStyleTest(s *suite, test *test) bool {
	sig := test.fn().Type().(*types.Signature)
	return test.method.decl != nil && test.method.decl.Body != nil &&
		isValidPrefixedName(test.fn().Name(), "Test") && sig.Results().Len() == 0 &&
		sig.Params().Len() >= 1 && sig.Params().Len() <= 2 &&
		types.Identical(sig.Params().At(0).Type(), s.tType) &&
		(sig.Params().Len() == 1 || isStructType(sig.Params().At(1).Type()))
}

func checkRequiredHeader(p *analysis.Pass, s *suite) {
	checkRequiredHeaderWithConfig(p, s, HeaderConfig{})
}

func checkRequiredHeaderWithConfig(p *analysis.Pass, s *suite, config HeaderConfig) {
	if len(config.Required) == 0 || !allureContext(s.tType) {
		return
	}
	inherited := map[string]bool{}
	possible := map[string]bool{}
	unknown := false
	if config.IncludeBeforeEach == nil || *config.IncludeBeforeEach {
		for _, hook := range s.hooks {
			if hook.fn.Name() != "BeforeEach" {
				continue
			}
			sig := hook.fn.Type().(*types.Signature)
			if hook.fn.Pkg() != nil && hook.fn.Pkg().Path() == testoImportPath && isTestoSuiteType(sig.Recv().Type()) {
				continue
			}
			if hook.decl == nil || hook.decl.Body == nil || sig.Params().Len() != 1 || sig.Results().Len() != 0 || !types.Identical(sig.Params().At(0).Type(), s.tType) {
				unknown = true
				break
			}
			unknown = collectHeader(p, hook.decl.Body, hook.fn.Origin().Type().(*types.Signature).Params().At(0), config, inherited, possible)
		}
	}
	for _, test := range s.tests {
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
		sig := test.fn().Origin().Type().(*types.Signature)
		localUnknown := collectHeader(p, test.method.decl.Body, sig.Params().At(0), config, found, uncertain)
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
			reportf(p, "TESTO028", test.fn().Pos(), "missing required test metadata: %s", strings.Join(missing, ", "))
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
			if fn.Pkg().Path() == allureImportPath {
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
			if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && sameObject(p.TypesInfo, sel.X, context) {
				fn := p.TypesInfo.ObjectOf(sel.Sel)
				if fn != nil && fn.Pkg() != nil && (fn.Pkg().Path() == allureImportPath || fn.Pkg().Path() == testoImportPath) {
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
	if len(call.Args) < 3 || !sameObject(info, call.Args[0], parent) {
		return false
	}
	if symbolOf(directFunction(info, call.Fun)) != (Symbol{Package: allureImportPath, Function: "Step"}) {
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
