package calls

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Local indexes function bodies by declaration. Bindings and paths belong to a particular use.
type Local struct {
	bodies map[*types.Func]*ast.BlockStmt
}

func IndexLocal(p *analysis.Pass) Local {
	bodies := make(map[*types.Func]*ast.BlockStmt)
	for _, file := range p.Files {
		for _, d := range file.Decls {
			if decl, ok := d.(*ast.FuncDecl); ok && decl.Body != nil {
				if fn, ok := p.TypesInfo.Defs[decl.Name].(*types.Func); ok {
					bodies[fn.Origin()] = decl.Body
				}
			}
		}
	}
	return Local{bodies: bodies}
}
