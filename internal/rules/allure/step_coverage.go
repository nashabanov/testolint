package allure

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/registry"
	"github.com/nashabanov/testolint/internal/reporting"
)

type operation struct {
	call    *ast.CallExpr
	site    *ast.CallExpr
	id      registry.ID
	covered bool
	nested  *types.Func
	path    calls.Path
}

type operationWalker struct {
	pass           *analysis.Pass
	facts          *calls.Facts
	bodies         calls.Local
	kinds          map[Symbol]registry.ID
	patterns       map[Symbol]registry.ID
	operations     []operation
	events         []phaseEvent
	collectPhases  bool
	suppressPhases bool
	helpers        map[*types.Func]helperFacts
}

func StepCoverage(config Config, selected registry.Selection) execution.SuiteCheck {
	return execution.SuiteFactory(func() execution.SuiteRule {
		var walker *operationWalker
		return func(ctx *execution.Context, s *model.Suite) {
			if !allureContext(s.TType) {
				return
			}
			if walker == nil {
				walker = newOperationWalker(ctx, config)
				walker.collectPhases = selected["TESTO030"]
			}
			walker.checkSuite(s, config)
		}
	})
}

func newOperationWalker(ctx *execution.Context, config Config) *operationWalker {
	w := &operationWalker{
		pass: ctx.Pass, collectPhases: true, facts: ctx.CallFacts(), bodies: ctx.LocalCalls(),
		kinds: builtinAssertions(), patterns: map[Symbol]registry.ID{}, helpers: map[*types.Func]helperFacts{},
	}
	// Built-ins are exact. Keep only configured patterns on the scan path.
	add := func(symbols []Symbol, id registry.ID) {
		for _, symbol := range symbols {
			if symbol.specificity() == 100 {
				w.kinds[symbol] = id
			} else {
				w.patterns[symbol] = id
			}
		}
	}
	add(config.Assertions, "TESTO031")
	add(config.Actions, "TESTO029")
	add(config.Ignore, "")
	return w
}

func (w *operationWalker) checkSuite(s *model.Suite, config Config) {
	p := w.pass
	for _, test := range s.Tests {
		if !validStyleTest(s, test) {
			continue
		}
		w.operations = nil
		w.events = nil
		w.walk(test.Method.Decl.Body, false, nil, 0)
		if w.collectPhases {
			reportPhases(p, w.events, config.Strict)
		}
		reported := map[struct {
			pos token.Pos
			id  registry.ID
		}]bool{}
		for _, op := range w.operations {
			if op.covered {
				continue
			}
			site := op.call
			message := "wrap this assertion in an Allure Step or Setup"
			if op.id == "TESTO029" {
				message = "wrap this action in an Allure Step or Setup"
			}
			var related []analysis.RelatedInformation
			if op.site != nil {
				site = op.site
				message = "wrap this helper call in a step in the test, or add the necessary steps inside the helper"
				related = append(op.path.Related(), analysis.RelatedInformation{Pos: op.call.Pos(), End: op.call.End(), Message: "uncovered operation inside helper"})
			}
			key := struct {
				pos token.Pos
				id  registry.ID
			}{site.Pos(), op.id}
			if reported[key] {
				continue
			}
			reported[key] = true
			reporting.Report(p, op.id, analysis.Diagnostic{Pos: site.Pos(), End: site.End(), Message: message, Related: related})
		}
	}
}

func (w *operationWalker) walk(node ast.Node, covered bool, site *ast.CallExpr, depth int) {
	if node == nil {
		return
	}
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BlockStmt:
			for _, stmt := range n.List {
				w.walk(stmt, covered, site, depth)
				if _, ok := stmt.(*ast.ReturnStmt); ok {
					break
				}
			}
			return false
		case *ast.BinaryExpr:
			if n.Op != token.LAND && n.Op != token.LOR {
				return true
			}
			w.walk(n.X, covered, site, depth)
			saved := w.suppressPhases
			w.suppressPhases = true
			w.walk(n.Y, covered, site, depth)
			w.suppressPhases = saved
			w.event(phaseEvent{})
			return false
		case *ast.IfStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SelectStmt, *ast.LabeledStmt:
			// Coverage remains lexical; unsupported control flow interrupts
			// phase inference rather than concatenating mutually exclusive paths.
			w.event(phaseEvent{})
			saved := w.suppressPhases
			w.suppressPhases = true
			ast.Inspect(n, func(child ast.Node) bool {
				if child == n {
					return true
				}
				if child != nil {
					w.walk(child, covered, site, depth)
				}
				return false
			})
			w.suppressPhases = saved
			return false
		case *ast.ReturnStmt:
			for _, result := range n.Results {
				w.walk(result, covered, site, depth)
			}
			return false
		case *ast.BranchStmt:
			w.event(phaseEvent{})
			return false
		case *ast.FuncLit:
			return false
		case *ast.GoStmt, *ast.DeferStmt:
			// Asynchronous and deferred bodies are not synchronous report containers.
			return false
		case *ast.CallExpr:
			// The callee (including its receiver) executes before arguments.
			// Walking a function literal still excludes its body.
			w.walk(n.Fun, covered, site, depth)
			for _, arg := range n.Args {
				w.walk(arg, covered, site, depth)
			}
			fn := w.facts.Function(w.pass.TypesInfo, n.Fun)
			symbol := Symbol(calls.SymbolOf(fn))
			if symbol.Package == model.AllureImportPath && symbol.Function != "" {
				switch symbol.Function {
				case "TearDown":
					return false
				case "Step", "Setup":
					saved := w.suppressPhases
					if symbol.Function == "Setup" {
						w.event(phaseEvent{call: n, site: site, phase: arrangePhase})
						w.suppressPhases = true
					}
					if len(n.Args) >= 3 {
						if callback, ok := ast.Unparen(n.Args[2]).(*ast.FuncLit); ok {
							w.walk(callback.Body, true, site, depth)
						} else {
							w.event(phaseEvent{})
						}
					}
					w.suppressPhases = saved
					return false
				}
			}
			id, classified := w.kind(symbol)
			if classified && id == "" {
				return false // Explicit ignore excludes the body, but arguments were visited above.
			}
			if id != "" {
				w.operations = append(w.operations, operation{call: n, site: site, id: id, covered: covered})
				phase := actionPhase
				if id == "TESTO031" {
					phase = assertPhase
				}
				w.event(phaseEvent{call: n, site: site, phase: phase})
			} else if edge, ok := w.bodies.Resolve(fn, n, nil); ok {
				if depth == 0 {
					w.helper(edge, covered)
				} else if !covered {
					// Store a call edge, never a transitive phase event.
					w.operations = append(w.operations, operation{call: n, nested: edge.Target})
				}
			}
			return false
		}
		return true
	})
}

// Helper summaries are context-independent: coverage is relative to the helper,
// and phase events retain their operation positions. Callsite rebasing happens
// when consumed. Nested calls are expanded only for uncovered operations.
type helperFacts struct {
	operations []operation
	events     []phaseEvent
}

func (w *operationWalker) summary(edge calls.Edge) helperFacts {
	fn := edge.Target
	facts, ok := w.helpers[fn]
	if !ok {
		operations, events, suppressed := w.operations, w.events, w.suppressPhases
		w.operations = nil
		w.events = nil
		w.suppressPhases = false
		w.walk(edge.Body, false, nil, 1)
		facts = helperFacts{w.operations, w.events}
		w.helpers[fn] = facts
		w.operations, w.events, w.suppressPhases = operations, events, suppressed
	}
	return facts
}

func (w *operationWalker) helper(edge calls.Edge, covered bool) {
	facts := w.summary(edge)
	for _, event := range facts.events {
		event.site = edge.Site
		w.event(event)
	}
	if !covered {
		w.expandCoverage(calls.Path{edge}, map[*types.Func]int{})
	}
}

// One traversal per outer callsite. A covered path cannot mask a later
// uncovered use. Only the first helper contributes events to TESTO030.
func (w *operationWalker) expandCoverage(path calls.Path, seen map[*types.Func]int) {
	last := path[len(path)-1]
	if depth, ok := seen[last.Target]; ok && depth <= len(path) {
		return
	}
	seen[last.Target] = len(path)
	for _, op := range w.summary(last).operations {
		if op.covered {
			continue
		}
		if op.nested != nil {
			if next, ok := w.bodies.Resolve(op.nested, op.call, path); ok {
				w.expandCoverage(append(path, next), seen)
			}
			continue
		}
		op.site = path[0].Site
		op.path = append(calls.Path(nil), path[1:]...)
		w.operations = append(w.operations, op)
	}
}

func (w *operationWalker) kind(symbol Symbol) (registry.ID, bool) {
	if id, ok := w.kinds[symbol]; ok {
		return id, true
	}
	best := -1
	var result registry.ID
	for pattern, id := range w.patterns {
		if pattern.matches(symbol) && pattern.specificity() > best {
			best, result = pattern.specificity(), id
		}
	}
	return result, best >= 0
}
