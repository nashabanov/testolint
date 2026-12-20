package safety

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

type fatalWalker struct {
	pass      *analysis.Pass
	facts     *calls.Facts
	bodies    calls.Local
	reported  map[*ast.GoStmt]bool
	remaining int
}

type fatalState struct {
	bindings calls.Bindings
	async    *ast.GoStmt
	path     calls.Path
}

func CheckFatal(ctx *execution.Context) {
	p, facts := ctx.Pass, ctx.CallFacts()
	w := fatalWalker{pass: p, facts: facts, bodies: ctx.LocalCalls(), reported: map[*ast.GoStmt]bool{}}
	root := func(body *ast.BlockStmt, param types.Object) {
		w.remaining = 4096
		w.walk(body, fatalState{bindings: calls.Bindings{param: param}})
	}
	for _, s := range ctx.Suites() {
		visitSuiteBodies(s, root)
	}
	// Literal runner roots outside suite methods. Skip dormant nested closures.
	for _, call := range facts.Calls() {
		if facts.EnclosingFunc(call) != nil {
			symbol := calls.SymbolOf(calls.DirectFunction(p.TypesInfo, call.Fun))
			if symbol.Package == model.TestoImportPath && (symbol.Function != "Test" || calls.ExecutedAdapter(p.TypesInfo, facts, call)) {
				if callback := runnerLiteral(symbol, call.Args); callback != nil {
					root(callback.Body, p.TypesInfo.TypeOf(callback).(*types.Signature).Params().At(0))
				}
			}
		}
	}
}

func runnerLiteral(s calls.Symbol, args []ast.Expr) *ast.FuncLit {
	index := -1
	switch s.Package {
	case model.TestoImportPath:
		switch s.Function {
		case "Run":
			index = 2
		case "RunTest":
			index = 1
		case "Test":
			index = 0
		}
	case model.AllureImportPath:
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

func (w *fatalWalker) walk(node ast.Node, state fatalState) {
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

func (w *fatalWalker) call(c *ast.CallExpr, state fatalState, spawn *ast.GoStmt) {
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
		state.bindings = state.bindings.Bind(info, c, info.TypeOf(lit).(*types.Signature), true)
		w.walk(lit.Body, state)
		return
	}
	fn := calls.DirectFunction(info, c.Fun)
	symbol := calls.SymbolOf(fn)
	if symbol.Package == model.TestoImportPath && symbol.Function == "Test" && !calls.ExecutedAdapter(info, w.facts, c) {
		return
	}
	if callback := runnerLiteral(symbol, c.Args); callback != nil {
		param := info.TypeOf(callback).(*types.Signature).Params().At(0)
		bindings := calls.Bindings{param: param}
		for obj, origin := range state.bindings {
			bindings[obj] = origin
		}
		w.walk(callback.Body, fatalState{bindings: bindings, path: state.path})
		return
	}
	if symbol.Package == model.TestoImportPath && symbol.Receiver == "T" {
		receiver, args := calls.Inputs(info, c)
		switch symbol.Method {
		case "Cleanup":
			if len(args) == 1 {
				if lit, ok := ast.Unparen(args[0]).(*ast.FuncLit); ok {
					state.async = nil
					w.walk(lit.Body, state)
				}
			}
		case "Fatal", "Fatalf", "FailNow", "Skip", "Skipf", "SkipNow":
			if state.async != nil && !w.reported[state.async] && state.bindings.Origin(info, receiver) != nil {
				w.reported[state.async] = true
				related := state.path.Related()
				related = append(related, analysis.RelatedInformation{Pos: c.Pos(), End: c.End(), Message: "Testo " + symbol.Method + " terminates the calling goroutine"})
				reporting.Report(w.pass, "TESTO032", analysis.Diagnostic{Pos: state.async.Pos(), End: state.async.End(), Message: "call " + symbol.Method + " from the test goroutine", Related: related})
			}
		}
		return
	}
	if edge, ok := w.bodies.Resolve(fn, c, state.path); ok && w.remaining > 0 {
		w.remaining--
		state.path = append(state.path, edge)
		state.bindings = state.bindings.Bind(info, c, edge.Target.Type().(*types.Signature), false)
		w.walk(edge.Body, state)
	}
}
