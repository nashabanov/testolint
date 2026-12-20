package discovery

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/nashabanov/testolint/internal/model"
)

func collectMethods(suite *model.Suite, decls map[*types.Func]*ast.FuncDecl) {
	// The method set contains exactly the selectable declared and promoted
	// methods, with instantiated signatures and Go's shadowing rules applied.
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
