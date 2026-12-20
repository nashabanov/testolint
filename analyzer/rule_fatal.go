package analyzer

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

type fatalWalker struct {
	pass      *analysis.Pass
	facts     *callFacts
	bodies    localCalls
	reported  map[*ast.GoStmt]bool
	remaining int
}

type execution struct {
	bindings contextBindings
	async    *ast.GoStmt
	path     callPath
}

func checkFatal(ctx *analysisContext) {
	p, facts := ctx.pass, ctx.facts()
	w := fatalWalker{pass: p, facts: facts, bodies: ctx.localCalls(), reported: map[*ast.GoStmt]bool{}}
	root := func(body *ast.BlockStmt, param types.Object) {
		w.remaining = 4096
		w.walk(body, execution{bindings: contextBindings{param: param}})
	}
	for _, s := range ctx.suites() {
		visitSuiteBodies(s, root)
	}
	// Literal runner roots outside suite methods. Skip dormant nested closures.
	for _, call := range facts.calls {
		if facts.functions[call] != nil {
			symbol := symbolOf(directFunction(p.TypesInfo, call.Fun))
			if symbol.Package == testoImportPath && (symbol.Function != "Test" || executedAdapter(p.TypesInfo, facts, call)) {
				if callback := runnerLiteral(symbol, call.Args); callback != nil {
					root(callback.Body, p.TypesInfo.TypeOf(callback).(*types.Signature).Params().At(0))
				}
			}
		}
	}
}

func runnerLiteral(s Symbol, args []ast.Expr) *ast.FuncLit {
	index := -1
	switch s.Package {
	case testoImportPath:
		switch s.Function {
		case "Run":
			index = 2
		case "RunTest":
			index = 1
		case "Test":
			index = 0
		}
	case allureImportPath:
		if s.Function == "Step" || s.Function == "Setup" || s.Function == "TearDown" {
			index = 2
		}
	}
	if index < 0 || index >= len(args) {
		return nil
	}
	lit, _ := ast.Unparen(args[index]).(*ast.FuncLit)
	return lit
}

func (w *fatalWalker) walk(node ast.Node, state execution) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.GoStmt:
			w.call(n.Call, state, n)
			return false
		case *ast.CallExpr:
			w.call(n, state, nil)
			return false
		}
		return true
	})
}

func (w *fatalWalker) call(c *ast.CallExpr, state execution, spawn *ast.GoStmt) {
	// Both the computed callee and arguments run before the new goroutine.
	w.walk(c.Fun, state)
	for _, arg := range c.Args {
		w.walk(arg, state)
	}
	if spawn != nil {
		state.async = spawn
	}
	info := w.pass.TypesInfo
	if lit, ok := ast.Unparen(c.Fun).(*ast.FuncLit); ok {
		state.bindings = state.bindings.bind(info, c, info.TypeOf(lit).(*types.Signature), true)
		w.walk(lit.Body, state)
		return
	}
	fn := directFunction(info, c.Fun)
	symbol := symbolOf(fn)
	if symbol.Package == testoImportPath && symbol.Function == "Test" && !executedAdapter(info, w.facts, c) {
		return
	}
	if callback := runnerLiteral(symbol, c.Args); callback != nil {
		param := info.TypeOf(callback).(*types.Signature).Params().At(0)
		bindings := contextBindings{param: param}
		for obj, origin := range state.bindings {
			bindings[obj] = origin
		}
		w.walk(callback.Body, execution{bindings: bindings, path: state.path})
		return
	}
	if symbol.Package == testoImportPath && symbol.Receiver == "T" {
		receiver, args := callInputs(info, c)
		switch symbol.Method {
		case "Cleanup":
			if len(args) == 1 {
				if lit, ok := ast.Unparen(args[0]).(*ast.FuncLit); ok {
					state.async = nil
					w.walk(lit.Body, state)
				}
			}
		case "Fatal", "Fatalf", "FailNow", "Skip", "Skipf", "SkipNow":
			if state.async != nil && !w.reported[state.async] && state.bindings.origin(info, receiver) != nil {
				w.reported[state.async] = true
				related := state.path.related()
				related = append(related, analysis.RelatedInformation{Pos: c.Pos(), End: c.End(), Message: "Testo " + symbol.Method + " terminates the calling goroutine"})
				report(w.pass, "TESTO032", analysis.Diagnostic{Pos: state.async.Pos(), End: state.async.End(), Message: "call " + symbol.Method + " from the test goroutine", Related: related})
			}
		}
		return
	}
	if edge, ok := w.bodies.resolve(fn, c, state.path); ok && w.remaining > 0 {
		w.remaining--
		state.path = append(state.path, edge)
		state.bindings = state.bindings.bind(info, c, edge.target.Type().(*types.Signature), false)
		w.walk(edge.body, state)
	}
}
