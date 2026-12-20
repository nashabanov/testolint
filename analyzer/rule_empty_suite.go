package analyzer

import (
	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func checkEmptySuite(p *analysis.Pass, suite *model.Suite) {
	for _, test := range suite.Tests {
		if model.IsValidPrefixedName(test.Func().Name(), "Test") {
			return
		}
	}
	obj := suite.Type.Obj()
	reporting.Reportf(p, "TESTO011", obj.Pos(),
		"suite %q contains no tests", obj.Name())
}
