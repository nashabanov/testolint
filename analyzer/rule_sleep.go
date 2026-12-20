package analyzer

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

type bodyVisitor func(*ast.BlockStmt, types.Object)

func visitSuiteBodies(s *model.Suite, visit bodyVisitor) {
	methods := append([]*model.Method{}, s.Hooks...)
	for _, t := range s.Tests {
		methods = append(methods, t.Method)
	}
	for _, m := range methods {
		if m.Decl == nil {
			continue
		}
		sig := m.Func.Type().(*types.Signature)
		if sig.Results().Len() != 0 || sig.Params().Len() < 1 || !types.Identical(sig.Params().At(0).Type(), s.TType) {
			continue
		}
		if model.IsValidPrefixedName(m.Func.Name(), "Test") {
			if sig.Params().Len() > 2 || (sig.Params().Len() == 2 && !model.IsStructType(sig.Params().At(1).Type())) {
				continue
			}
		} else if !model.IsHookMethod(m.Func.Name()) || sig.Params().Len() != 1 {
			continue
		}
		if m.Decl.Body != nil {
			visit(m.Decl.Body, m.Func.Origin().Type().(*types.Signature).Params().At(0))
		}
	}
}
func visitRunnerBodies(p *analysis.Pass, facts *calls.Facts, visit bodyVisitor) {
	for _, c := range facts.Calls() {
		fn := calls.DirectFunction(p.TypesInfo, c.Fun)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != model.TestoImportPath {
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

func checkSleep(ctx *execution.Context) {
	p, facts := ctx.Pass, ctx.CallFacts()
	bodies := ctx.LocalCalls()
	// The lexical result is independent of argument values. Revisit only
	// when a shorter path gives the body a larger remaining budget.
	seen := map[*ast.BlockStmt]int{}
	reported := map[*ast.CallExpr]bool{}
	var walk func(*ast.BlockStmt, calls.Path)
	walk = func(body *ast.BlockStmt, path calls.Path) {
		if depth, ok := seen[body]; ok && depth <= len(path) {
			return
		}
		seen[body] = len(path)
		ast.Inspect(body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn := calls.DirectFunction(p.TypesInfo, c.Fun)
			if fn == nil {
				return true
			}
			if fn.Pkg() != nil && fn.Pkg().Path() == "time" && fn.Name() == "Sleep" && !reported[c] {
				reported[c] = true
				reporting.Report(p, "TESTO027", analysis.Diagnostic{Pos: c.Pos(), Message: "avoid time.Sleep in tests; use polling or another condition-based wait", Related: path.Related()})
			} else if edge, ok := bodies.Resolve(fn, c, path); ok {
				walk(edge.Body, append(path, edge))
			}
			return true
		})
	}
	root := func(body *ast.BlockStmt, _ types.Object) { walk(body, nil) }
	for _, s := range ctx.Suites() {
		visitSuiteBodies(s, root)
	}
	visitRunnerBodies(p, facts, root)
}
