package analyzer

import (
	"go/types"

	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func checkTestSignature(ctx *execution.Context, suite *model.Suite) {
	for _, test := range suite.Tests {
		sig, ok := test.Func().Type().(*types.Signature)
		if !ok {
			continue
		}

		params := sig.Params()

		if params.Len() != 1 && params.Len() != 2 {
			reporting.Reportf(ctx.Pass, "TESTO001", test.Method.Pos(suite),
				"invalid test signature: expected func(T) or func(T, struct{...})",
			)
			continue
		}

		if !types.Identical(params.At(0).Type(), suite.TType) {
			reporting.Reportf(ctx.Pass, "TESTO001", test.Method.Pos(suite),
				"invalid test signature: first parameter must match suite T",
			)
			continue
		}

		if params.Len() == 2 && !model.IsStructType(params.At(1).Type()) {
			reporting.Reportf(ctx.Pass, "TESTO001", test.Method.Pos(suite),
				"invalid test signature: second parameter must be a struct",
			)
		}

		if sig.Results().Len() != 0 {
			reporting.Reportf(ctx.Pass, "TESTO001", test.Method.Pos(suite),
				"test must not return values",
			)
		}
	}
}
