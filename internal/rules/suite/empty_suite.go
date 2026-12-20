package suite

import (
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func CheckEmptySuite(ctx *execution.Context, suite *model.Suite) {
	for _, test := range suite.Tests {
		if model.IsValidPrefixedName(test.Func().Name(), "Test") {
			return
		}
	}
	obj := suite.Type.Obj()
	reporting.Reportf(ctx.Pass, "TESTO011", obj.Pos(),
		"suite %q contains no tests", obj.Name())
}
