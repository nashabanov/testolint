package discovery

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/model"
)

// Runs resolves Testo entry points using the caller's shared facts. It requests
// suite models only when there is at least one run to link. Only direct local
// aliases with no reassignment or address-taking are resolved.
func Runs(p *analysis.Pass, facts *calls.Facts, suites func() []*model.Suite) []*model.Run {
	var result []*model.Run
	for _, call := range facts.Calls() {
		fn := facts.Function(p.TypesInfo, call.Fun)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != model.TestoImportPath {
			continue
		}
		sig, ok := fn.Type().(*types.Signature)
		if !ok || sig.Recv() != nil {
			continue
		}
		var kind model.RunKind
		switch fn.Name() {
		case "RunSuite":
			kind = model.RunSuite
		case "RunSubSuite":
			kind = model.RunSubSuite
		default:
			continue
		}
		if len(call.Args) < 2 {
			continue
		}
		suiteExpr := call.Args[1]
		suiteValue := facts.Value(p.TypesInfo, suiteExpr)
		result = append(result, &model.Run{
			Kind:          kind,
			Call:          call,
			SuiteExpr:     suiteExpr,
			EnclosingFunc: facts.EnclosingFunc(call),
			SuiteType:     p.TypesInfo.TypeOf(suiteExpr),
			SuiteValue:    suiteValue,
		})
	}
	if len(result) > 0 {
		linkRuns(result, suites())
	}
	return result
}

func linkRuns(runs []*model.Run, suites []*model.Suite) {
	models := make(map[types.Type]*model.Suite, len(suites))
	for _, suite := range suites {
		models[suite.Type] = suite
	}
	for _, call := range runs {
		if call.SuiteType != nil {
			t := types.Unalias(call.SuiteType)
			if ptr, ok := t.(*types.Pointer); ok {
				t = types.Unalias(ptr.Elem())
			}
			call.Suite = models[t]
		}
	}
}
