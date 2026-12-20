package analyzer

import (
	"go/types"

	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func checkOrphanCasesProvider(ctx *execution.Context, suite *model.Suite) {
	// A malformed test may hide provider references; avoid secondary orphan reports.
	for _, test := range suite.Tests {
		sig := test.Func().Type().(*types.Signature)
		if sig.Params().Len() > 1 && !test.ValidParams(suite) {
			return
		}
	}
	used := make(map[string]struct{})

	for _, test := range suite.Tests {
		for _, param := range test.Params {
			used[param.Name] = struct{}{}
		}
	}

	for _, provider := range suite.Cases {
		if !model.IsValidPrefixedName(provider.Func.Name(), "Cases") {
			continue
		}

		name := model.CasesName(provider)

		if _, ok := used[name]; ok {
			continue
		}

		reporting.Reportf(ctx.Pass, "TESTO006", provider.Pos(suite),
			"Cases%s is not used by any test parameter",
			name,
		)
	}
}
