package analyzer

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/model"
)

func checkHookSignature(p *analysis.Pass, suite *model.Suite) {
	for _, hook := range suite.Hooks {
		sig, ok := hook.Func.Type().(*types.Signature)
		if !ok {
			continue
		}

		params := sig.Params()

		if params.Len() != 1 {
			reportf(p, "TESTO002", hook.Pos(suite),
				"invalid hook signature: expected func(T)",
			)
			continue
		}

		if suite.TType != nil &&
			!types.Identical(params.At(0).Type(), suite.TType) {
			reportf(p, "TESTO002", hook.Pos(suite),
				"invalid hook signature: parameter must match suite T",
			)
		}

		if sig.Results().Len() != 0 {
			reportf(p, "TESTO002", hook.Pos(suite),
				"hook must not return values",
			)
		}
	}
}
