package suite

import (
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/reporting"
)

func CheckMalformedTestName(ctx *execution.Context, suite *model.Suite) {
	for _, test := range suite.Tests {
		name := test.Func().Name()

		if model.IsValidPrefixedName(name, "Test") {
			continue
		}

		reporting.Reportf(ctx.Pass, "TESTO007", test.Method.Pos(suite),
			"malformed test name %q: suffix must be empty or start with a non-lowercase rune",
			name,
		)
	}
}

func CheckMalformedCasesName(ctx *execution.Context, suite *model.Suite) {
	for _, provider := range suite.Cases {
		name := provider.Func.Name()

		if model.IsValidPrefixedName(name, "Cases") {
			continue
		}

		reporting.Reportf(ctx.Pass, "TESTO008", provider.Pos(suite),
			"malformed cases provider name %q: suffix must be empty or start with a non-lowercase rune",
			name,
		)
	}
}
