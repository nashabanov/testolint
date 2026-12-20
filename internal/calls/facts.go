// Package calls indexes package-local declarations and resolves call sites.
package calls

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

// Facts keeps package-local initializers and invalidates every reassigned or
// address-taken variable, including captured variables. No flow is inferred.
type Facts struct {
	values    map[types.Object]ast.Expr
	invalid   map[types.Object]bool
	calls     []*ast.CallExpr
	functions map[*ast.CallExpr]*ast.FuncDecl
	parents   map[ast.Node]ast.Node
}

func Collect(p *analysis.Pass) *Facts {
	if p.TypesInfo == nil {
		return &Facts{}
	}
	localValues := make(map[types.Object]ast.Expr)
	invalid := make(map[types.Object]bool)
	parents := make(map[ast.Node]ast.Node)
	var calls []*ast.CallExpr
	functions := make(map[*ast.CallExpr]*ast.FuncDecl)
	record := func(id *ast.Ident, expr ast.Expr) {
		obj, ok := p.TypesInfo.Defs[id].(*types.Var)
		if !ok || obj.Parent() == nil || p.Pkg == nil || obj.Parent() == p.Pkg.Scope() {
			return
		}
		localValues[obj] = expr
	}
	invalidate := func(expr ast.Expr) {
		if id, ok := ast.Unparen(expr).(*ast.Ident); ok {
			if obj := p.TypesInfo.ObjectOf(id); obj != nil {
				invalid[obj] = true
			}
		}
	}
	for _, file := range p.Files {
		ast.PreorderStack(file, nil, func(n ast.Node, stack []ast.Node) bool {
			if len(stack) > 0 {
				parents[n] = stack[len(stack)-1]
			}
			switch n := n.(type) {
			case *ast.CallExpr:
				calls = append(calls, n)
				functions[n] = enclosingFunc(stack)
			case *ast.ValueSpec:
				if len(n.Values) == 0 {
					for _, id := range n.Names {
						record(id, nil)
					}
				} else if len(n.Names) == len(n.Values) {
					for i, id := range n.Names {
						record(id, n.Values[i])
					}
				}
			case *ast.AssignStmt:
				for i, lhs := range n.Lhs {
					id, ok := lhs.(*ast.Ident)
					if ok && n.Tok == token.DEFINE && p.TypesInfo.Defs[id] != nil {
						if len(n.Lhs) == len(n.Rhs) {
							record(id, n.Rhs[i])
						}
					} else {
						invalidate(lhs)
					}
				}
			case *ast.RangeStmt:
				if n.Tok == token.ASSIGN {
					if n.Key != nil {
						invalidate(n.Key)
					}
					if n.Value != nil {
						invalidate(n.Value)
					}
				}
			case *ast.UnaryExpr:
				if n.Op == token.AND {
					invalidate(n.X)
				}
			}
			return true
		})
	}
	return &Facts{localValues, invalid, calls, functions, parents}
}

// A call inside a function literal belongs to that literal, even when it is
// nested in a method. It cannot be treated as a direct call by the method.
func enclosingFunc(stack []ast.Node) *ast.FuncDecl {
	for _, node := range slices.Backward(stack) {
		switch node := node.(type) {
		case *ast.FuncDecl:
			return node
		case *ast.FuncLit:
			return nil
		}
	}
	return nil
}

// Calls returns the package calls in traversal order. The slice is read-only.
func (f *Facts) Calls() []*ast.CallExpr { return f.calls }

func (f *Facts) EnclosingFunc(call *ast.CallExpr) *ast.FuncDecl { return f.functions[call] }

func (f *Facts) Parent(node ast.Node) ast.Node { return f.parents[node] }

func (f *Facts) Invalid(obj types.Object) bool { return f.invalid[obj] }
