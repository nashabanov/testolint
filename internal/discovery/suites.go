// Package discovery builds Testo suite and run models for one Go package.
package discovery

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/model"
)

// Suites finds local, non-generic named structs that implement the Testo marker.
func Suites(p *analysis.Pass) []*model.Suite {
	var result []*model.Suite
	decls := make(map[*types.Func]*ast.FuncDecl)
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil {
				continue
			}
			if f, ok := p.TypesInfo.ObjectOf(fn.Name).(*types.Func); ok {
				decls[f.Origin()] = fn
			}
		}
	}

	// Discover package-level named types before examining any methods.
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || typeSpec.Assign.IsValid() {
					continue
				}
				obj, ok := p.TypesInfo.ObjectOf(typeSpec.Name).(*types.TypeName)
				if !ok {
					continue
				}
				named, ok := obj.Type().(*types.Named)
				if !ok || named.TypeParams().Len() != 0 {
					continue
				}
				if _, ok := named.Underlying().(*types.Struct); !ok {
					continue
				}
				methodSet := types.NewMethodSet(types.NewPointer(named))
				tType := model.TestoTType(methodSet)
				if tType == nil {
					continue
				}
				suite := &model.Suite{
					Type:        named,
					TType:       tType,
					MethodSet:   methodSet,
					CasesByName: make(map[string]*model.Method),
				}
				result = append(result, suite)
			}
		}
	}

	for _, suite := range result {
		collectMethods(suite, decls)
	}
	return result
}
