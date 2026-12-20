package calls

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

type Edge struct {
	Site   *ast.CallExpr
	Target *types.Func
	Body   *ast.BlockStmt
}

// Path contains the active helper calls from the root to the current body.
type Path []Edge

// A missing body, cycle or exhausted path is unknown. Keep independent effects.
const maxHelperDepth = 32

func (b Local) Resolve(fn *types.Func, site *ast.CallExpr, path Path) (Edge, bool) {
	if fn == nil || len(path) >= maxHelperDepth {
		return Edge{}, false
	}
	fn = fn.Origin()
	body := b.bodies[fn]
	if body == nil {
		return Edge{}, false
	}
	for _, edge := range path {
		if edge.Target == fn {
			return Edge{}, false
		}
	}
	return Edge{site, fn, body}, true
}

func (path Path) Related() []analysis.RelatedInformation {
	var result []analysis.RelatedInformation
	for _, edge := range path {
		result = append(result, analysis.RelatedInformation{Pos: edge.Site.Pos(), End: edge.Site.End(), Message: "call to " + edge.Target.Name()})
	}
	return result
}
