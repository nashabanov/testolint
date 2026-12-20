// Package model describes Testo suites and runs using Go type information.
package model

import (
	"go/ast"
	"go/token"
	"go/types"
)

type Suite struct {
	Type      *types.Named
	TType     types.Type
	MethodSet *types.MethodSet

	Tests []*Test
	Cases []*Method
	Hooks []*Method

	CasesByName map[string]*Method
}

type Method struct {
	Func *types.Func
	// Decl is optional and available only for declarations in this pass.
	// Func remains the semantic identity, including instantiated methods.
	Decl *ast.FuncDecl
}

type Param struct {
	Name string
	Type types.Type
	Pos  token.Pos
}

type Test struct {
	Method *Method
	Params []Param
}

// Pos reports local methods at their declaration, and imported methods at
// the local suite that exposes them. Dependency files are outside this pass.
func (m *Method) Pos(suite *Suite) token.Pos {
	if m.Func.Pkg() != suite.Type.Obj().Pkg() || !m.Func.Pos().IsValid() {
		return suite.Type.Obj().Pos()
	}
	return m.Func.Pos()
}

func (t *Test) Func() *types.Func {
	return t.Method.Func
}
