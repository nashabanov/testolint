package analyzer

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/analysis"
)

type bodyVisitor func(*ast.BlockStmt, types.Object)

func visitSuiteBodies(s *suite, visit bodyVisitor) {
	methods := append([]*method{}, s.hooks...)
	for _, t := range s.tests {
		methods = append(methods, t.method)
	}
	for _, m := range methods {
		if m.decl == nil {
			continue
		}
		sig := m.fn.Type().(*types.Signature)
		if sig.Results().Len() != 0 || sig.Params().Len() < 1 || !types.Identical(sig.Params().At(0).Type(), s.tType) {
			continue
		}
		if isValidPrefixedName(m.fn.Name(), "Test") {
			if sig.Params().Len() > 2 || (sig.Params().Len() == 2 && !isStructType(sig.Params().At(1).Type())) {
				continue
			}
		} else if !isHookMethod(m.fn.Name()) || sig.Params().Len() != 1 {
			continue
		}
		if m.decl.Body != nil {
			visit(m.decl.Body, m.fn.Origin().Type().(*types.Signature).Params().At(0))
		}
	}
}
func visitRunnerBodies(p *analysis.Pass, facts *callFacts, visit bodyVisitor) {
	for _, c := range facts.calls {
		fn := directFunction(p.TypesInfo, c.Fun)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != testoImportPath {
			continue
		}
		if fn.Name() != "Run" && fn.Name() != "RunTest" && fn.Name() != "Test" {
			continue
		}
		for _, arg := range c.Args {
			if lit, ok := ast.Unparen(arg).(*ast.FuncLit); ok {
				sig := p.TypesInfo.TypeOf(lit).(*types.Signature)
				if sig.Params().Len() == 0 {
					visit(lit.Body, nil)
				} else {
					visit(lit.Body, sig.Params().At(0))
				}
			}
		}
	}
}

func checkSleep(ctx *analysisContext) {
	p, facts := ctx.pass, ctx.facts()
	bodies := ctx.localCalls()
	// The lexical result is independent of argument values. Revisit only
	// when a shorter path gives the body a larger remaining budget.
	seen := map[*ast.BlockStmt]int{}
	reported := map[*ast.CallExpr]bool{}
	var walk func(*ast.BlockStmt, callPath)
	walk = func(body *ast.BlockStmt, path callPath) {
		if depth, ok := seen[body]; ok && depth <= len(path) {
			return
		}
		seen[body] = len(path)
		ast.Inspect(body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn := directFunction(p.TypesInfo, c.Fun)
			if fn == nil {
				return true
			}
			if fn.Pkg() != nil && fn.Pkg().Path() == "time" && fn.Name() == "Sleep" && !reported[c] {
				reported[c] = true
				report(p, "TESTO027", analysis.Diagnostic{Pos: c.Pos(), Message: "avoid time.Sleep in tests; use polling or another condition-based wait", Related: path.related()})
			} else if edge, ok := bodies.resolve(fn, c, path); ok {
				walk(edge.body, append(path, edge))
			}
			return true
		})
	}
	root := func(body *ast.BlockStmt, _ types.Object) { walk(body, nil) }
	for _, s := range ctx.suites() {
		visitSuiteBodies(s, root)
	}
	visitRunnerBodies(p, facts, root)
}
