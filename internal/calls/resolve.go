package calls

import (
	"go/ast"
	"go/types"
)

func DirectFunction(info *types.Info, expr ast.Expr) *types.Func {
	var obj types.Object
	switch f := FunctionExpr(expr).(type) {
	case *ast.Ident:
		obj = info.ObjectOf(f)
	case *ast.SelectorExpr:
		obj = info.ObjectOf(f.Sel)
	}
	fn, _ := obj.(*types.Func)
	return fn
}

func (f *Facts) Function(info *types.Info, expr ast.Expr) *types.Func {
	fun := FunctionExpr(expr)
	if id, ok := fun.(*ast.Ident); ok {
		obj := info.ObjectOf(id)
		if value := f.values[obj]; value != nil && !f.invalid[obj] {
			fun = FunctionExpr(value)
		}
	}
	return DirectFunction(info, fun)
}

func (f *Facts) Value(info *types.Info, expr ast.Expr) ast.Expr {
	if id, ok := ast.Unparen(expr).(*ast.Ident); ok {
		obj := info.ObjectOf(id)
		if value, known := f.values[obj]; known && !f.invalid[obj] {
			return value
		}
	}
	return expr
}

func FunctionExpr(expr ast.Expr) ast.Expr {
	for {
		switch e := ast.Unparen(expr).(type) {
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		default:
			return e
		}
	}
}

func ParentWithoutParens(facts *Facts, node ast.Node) (ast.Node, ast.Node) {
	for {
		parent := facts.parents[node]
		if _, ok := parent.(*ast.ParenExpr); !ok {
			return node, parent
		}
		node = parent
	}
}

func ExecutedAdapter(info *types.Info, facts *Facts, call *ast.CallExpr) bool {
	node, parent := ParentWithoutParens(facts, call)
	outer, ok := parent.(*ast.CallExpr)
	if !ok {
		return false
	}
	if outer.Fun == node {
		return true
	}
	if len(outer.Args) != 2 || outer.Args[1] != node {
		return false
	}
	sel, ok := ast.Unparen(outer.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	selection := info.Selections[sel]
	if selection == nil || selection.Kind() != types.MethodVal {
		return false
	}
	fn := selection.Obj()
	return fn.Pkg() != nil && fn.Pkg().Path() == "testing" && fn.Name() == "Run"
}

func SameObject(info *types.Info, expr ast.Expr, object types.Object) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && info.ObjectOf(id) == object
}
