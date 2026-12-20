package analyzer

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/model"
)

func discoverSuites(p *analysis.Pass) []*model.Suite {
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

	// The method set contains exactly the selectable declared and promoted
	// methods, with instantiated signatures and Go's shadowing rules applied.
	for _, suite := range result {
		for selection := range suite.MethodSet.Methods() {
			f := selection.Obj().(*types.Func)
			method := &model.Method{Func: f, Decl: decls[f.Origin()]}
			switch name := f.Name(); {
			case strings.HasPrefix(name, "Test"):
				suite.Tests = append(suite.Tests, testFromMethod(method, suite))
			case strings.HasPrefix(name, "Cases") && name != "Cases":
				suite.Cases = append(suite.Cases, method)
				suite.CasesByName[model.CasesName(method)] = method
			case model.IsHookMethod(name):
				suite.Hooks = append(suite.Hooks, method)
			}
		}
	}

	return result
}

func testFromMethod(method *model.Method, suite *model.Suite) *model.Test {
	test := &model.Test{
		Method: method,
	}

	sig, ok := method.Func.Type().(*types.Signature)
	if !ok {
		return test
	}

	params := sig.Params()

	if params.Len() < 2 {
		return test
	}

	paramStruct, ok := params.At(1).Type().Underlying().(*types.Struct)
	if !ok {
		return test
	}

	for field := range paramStruct.Fields() {
		pos := field.Pos()
		if !pos.IsValid() || field.Pkg() != suite.Type.Obj().Pkg() {
			pos = method.Pos(suite)
		}

		test.Params = append(test.Params, model.Param{
			Name: field.Name(),
			Type: field.Type(),
			Pos:  pos,
		})
	}

	return test
}
