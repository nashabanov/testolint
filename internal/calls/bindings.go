package calls

import (
	"go/ast"
	"go/types"
)

// Bindings map the callee's parameter or receiver to its originating
// test or runner parameter. An absent entry is unknown.
type Bindings map[types.Object]types.Object

func (b Bindings) Origin(info *types.Info, x ast.Expr) types.Object {
	if x == nil {
		return nil
	}
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		return b[info.ObjectOf(id)]
	}
	return nil
}

func Inputs(info *types.Info, c *ast.CallExpr) (ast.Expr, []ast.Expr) {
	if sel, ok := FunctionExpr(c.Fun).(*ast.SelectorExpr); ok {
		if selection := info.Selections[sel]; selection != nil {
			switch selection.Kind() {
			case types.MethodVal:
				return sel.X, c.Args
			case types.MethodExpr:
				if len(c.Args) > 0 {
					return c.Args[0], c.Args[1:]
				}
			}
		}
	}
	return nil, c.Args
}

func (b Bindings) Bind(info *types.Info, c *ast.CallExpr, sig *types.Signature, capture bool) Bindings {
	next := Bindings{}
	if capture {
		for obj, root := range b {
			next[obj] = root
		}
	}
	receiver, args := Inputs(info, c)
	if sig.Recv() != nil {
		next[sig.Recv()] = b.Origin(info, receiver)
	}
	for i := 0; i < len(args) && i < sig.Params().Len(); i++ {
		next[sig.Params().At(i)] = b.Origin(info, args[i])
	}
	return next
}
