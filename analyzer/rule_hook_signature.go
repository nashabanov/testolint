package analyzer

import (
	"go/types"

	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func checkHookSignature(ctx *execution.Context, suite *model.Suite) {
	for _, hook := range suite.Hooks {
		sig, ok := hook.Func.Type().(*types.Signature)
		if !ok {
			continue
		}

		params := sig.Params()

		if params.Len() != 1 {
			reporting.Reportf(ctx.Pass, "TESTO002", hook.Pos(suite),
				"invalid hook signature: expected func(T)",
			)
			continue
		}

		if suite.TType != nil &&
			!types.Identical(params.At(0).Type(), suite.TType) {
			reporting.Reportf(ctx.Pass, "TESTO002", hook.Pos(suite),
				"invalid hook signature: parameter must match suite T",
			)
		}

		if sig.Results().Len() != 0 {
			reporting.Reportf(ctx.Pass, "TESTO002", hook.Pos(suite),
				"hook must not return values",
			)
		}
	}
}
