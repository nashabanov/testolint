package allure

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/nashabanov/testolint/internal/execution"
)

func TestDisabledPhases(t *testing.T) {
	style := Config{
		Actions: []Symbol{
			{Package: "step_coverage", Function: "action"},
			{Package: "step_coverage/remote", Receiver: "Client", Method: "Send"},
			{Package: "step_coverage/remote", Function: "Send"},
		},
		Assertions: []Symbol{{Package: "step_coverage", Function: "verify"}},
	}

	wrapper := &analysis.Analyzer{Name: "disabledphases", Doc: "check coverage without collecting phases"}
	wrapper.Run = func(p *analysis.Pass) (any, error) {
		ctx := execution.NewContext(p)
		walker := newOperationWalker(ctx, style)
		walker.collectPhases = false
		for _, suite := range ctx.Suites() {
			if !allureContext(suite.TType) {
				continue
			}
			walker.checkSuite(suite, style)
			if len(walker.events) != 0 {
				t.Error("phase events collected with phase analysis disabled")
			}
		}
		if len(walker.helpers) == 0 {
			t.Error("expected helper summaries")
		}
		for _, facts := range walker.helpers {
			if len(facts.events) != 0 {
				t.Error("cached disabled phase events")
			}
		}
		return nil, nil
	}
	dir, err := filepath.Abs("../../../analyzer/testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, wrapper, "step_coverage")
}
