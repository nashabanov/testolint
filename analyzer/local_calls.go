package analyzer

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/analysis"
)

// Only declarations are cached. Bindings and paths belong to a particular use.
type localCalls map[*types.Func]*ast.BlockStmt

func indexLocalCalls(p *analysis.Pass) localCalls {
	bodies := localCalls{}
	for _, file := range p.Files {
		for _, d := range file.Decls {
			if decl, ok := d.(*ast.FuncDecl); ok && decl.Body != nil {
				if fn, ok := p.TypesInfo.Defs[decl.Name].(*types.Func); ok {
					bodies[fn.Origin()] = decl.Body
				}
			}
		}
	}
	return bodies
}

func directFunction(info *types.Info, expr ast.Expr) *types.Func {
	var obj types.Object
	switch f := runFunctionExpr(expr).(type) {
	case *ast.Ident:
		obj = info.ObjectOf(f)
	case *ast.SelectorExpr:
		obj = info.ObjectOf(f.Sel)
	}
	fn, _ := obj.(*types.Func)
	return fn
}

type localEdge struct {
	site   *ast.CallExpr
	target *types.Func
	body   *ast.BlockStmt
}
type callPath []localEdge

// A missing body, cycle or exhausted path is unknown. Keep independent effects.
const maxHelperDepth = 32

func (b localCalls) resolve(fn *types.Func, site *ast.CallExpr, path callPath) (localEdge, bool) {
	if fn == nil || len(path) >= maxHelperDepth {
		return localEdge{}, false
	}
	fn = fn.Origin()
	body := b[fn]
	if body == nil {
		return localEdge{}, false
	}
	for _, edge := range path {
		if edge.target == fn {
			return localEdge{}, false
		}
	}
	return localEdge{site, fn, body}, true
}

func (path callPath) related() []analysis.RelatedInformation {
	var result []analysis.RelatedInformation
	for _, edge := range path {
		result = append(result, analysis.RelatedInformation{Pos: edge.site.Pos(), End: edge.site.End(), Message: "call to " + edge.target.Name()})
	}
	return result
}
