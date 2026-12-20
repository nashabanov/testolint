package analyzer

import (
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/discovery"
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
)

type buildCounts struct{ suites, facts, local, runs int }

func TestAnalysisDependencies(t *testing.T) {
	for _, pkg := range []string{"shared_analysis", "test_signature"} {
		t.Run(pkg, func(t *testing.T) {
			fixture := Analyzer
			if pkg == "shared_analysis" {
				fixture = sharedAnalyzer(t, pkg)
			}
			a := &analysis.Analyzer{Name: "dependencies", Doc: "check lazy package analysis"}
			a.Run = func(p *analysis.Pass) (any, error) {
				// Fixture diagnostics belong to TestAnalyzer. Here we check the
				// work performed by each selection on the same loaded package.
				pass := *p
				pass.Report = func(analysis.Diagnostic) {}
				suiteOnly := buildCounts{suites: 1}
				shared := buildCounts{suites: 1, facts: 1, local: 1}
				allure := shared
				if pkg == "test_signature" {
					allure = suiteOnly
				}
				for _, tc := range []struct {
					name string
					ids  []string
					want buildCounts
				}{
					{"none", nil, buildCounts{}},
					{"signature", []string{"TESTO001"}, suiteOnly},
					{"noRunSites", []string{"TESTO012"}, buildCounts{facts: 1, runs: 1}},
					{"callbacks", []string{"TESTO019"}, buildCounts{facts: 1}},
					{"sleep", []string{"TESTO027"}, shared},
					{"fatal", []string{"TESTO032"}, shared},
					{"allure", []string{"TESTO029", "TESTO030", "TESTO031"}, allure},
					{"combined", []string{"TESTO027", "TESTO029", "TESTO030", "TESTO031", "TESTO032"}, shared},
					{"withRuns", []string{"TESTO012", "TESTO027", "TESTO029", "TESTO032"}, buildCounts{1, 1, 1, 1}},
				} {
					selected, err := resolveConfig(Config{DisableAll: true, Enable: tc.ids})
					if err != nil {
						return nil, err
					}
					rules := selectedRules(selected)
					for i := range 2 {
						got, err := countBuilds(&pass, rules)
						if err != nil {
							return nil, err
						}
						if got != tc.want {
							t.Errorf("%s run %d: got %+v, want %+v", tc.name, i+1, got, tc.want)
						}
					}
				}
				return fixture.Run(p)
			}
			analysistest.Run(t, analysistest.TestData(), a, pkg)
		})
	}
}

func countBuilds(p *analysis.Pass, rules execution.RuleSet) (buildCounts, error) {
	var counts buildCounts
	build := execution.Builders{
		Suites:     func(p *analysis.Pass) []*model.Suite { counts.suites++; return discovery.Suites(p) },
		CallFacts:  func(p *analysis.Pass) *calls.Facts { counts.facts++; return calls.Collect(p) },
		LocalCalls: func(p *analysis.Pass) calls.Local { counts.local++; return calls.IndexLocal(p) },
		Runs: func(p *analysis.Pass, facts *calls.Facts, suites func() []*model.Suite) []*model.Run {
			counts.runs++
			return discovery.Runs(p, facts, suites)
		},
	}
	_, err := build.Run(p, rules)
	return counts, err
}
