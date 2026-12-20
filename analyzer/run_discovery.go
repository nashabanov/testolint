package analyzer

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/model"
)

// discoverRuns identifies calls independently of suite declarations and rules.
// Local function aliases are accepted only with a direct initializer and no
// reassignment or address-taking anywhere in the package. This deliberately
// avoids making control-flow or execution-order assumptions.
func discoverRuns(p *analysis.Pass) []*model.Run {
	if p.TypesInfo == nil {
		return nil
	}
	return discoverRunsWithFacts(p, calls.Collect(p))
}

func discoverRunsWithFacts(p *analysis.Pass, facts *calls.Facts) []*model.Run {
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
			Kind: kind, Call: call, SuiteExpr: suiteExpr, EnclosingFunc: facts.EnclosingFunc(call),
			SuiteType: p.TypesInfo.TypeOf(suiteExpr), SuiteValue: suiteValue,
		})
	}
	return result
}
