package analyzer

import (
	"go/types"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/nashabanov/testolint/internal/discovery"
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/registry"
	"github.com/nashabanov/testolint/internal/reporting"
	"github.com/nashabanov/testolint/internal/rules"
)

func TestAnalyzer(t *testing.T) {
	tests := []string{
		"reporting",
		"shared_analysis",
		"fatal_async",
		"operation_ignore", "operation_patterns",
		"header_no_hook",
		"assertions",
		"phases_strict",
		"phases_relaxed",
		"step_coverage",
		"required_header",
		"header_config",
		"style",
		"no_sleep",
		"message_links",
		"config_selection",
		"config_reverse",
		"config_none",
		"plugin_parent_nil",
		"provider_before_each",
		"construction",
		"execution_safety",
		"premature_teardown",
		"parallel_safety",
		"parallel_coverage",
		"duplicate_parallel",
		"wrongpackage",
		"robustness",
		"no_suites",
		"test_signature",
		"hook_signature",
		"cases_signature",
		"parametrization",
		"naming",
		"param_visibility",
		"discovery",
		"run_discovery",
		"run_links",
		"run_pipeline",
		"nil_suite",
		"recursive_subsuite",
		"promotion",
		"empty_cases",
		"empty_make_shadow",
		"empty_suite",
	}

	for _, tt := range tests {
		t.Run(tt, func(t *testing.T) {
			analyzer := Analyzer
			if tt == "reporting" {
				analyzer = &analysis.Analyzer{
					Name: "reportingtest",
					Doc:  "check filtering and deduplication in the rule pipeline",
					Run: func(p *analysis.Pass) (any, error) {
						checks := rules.Build(registry.Selection{"TESTO019": true}, StyleConfig{}.internal())
						// Run the multi-ID checker twice to exercise the shared reporter.
						checks.Packages = append(checks.Packages, checks.Packages...)
						return execution.Run(p, checks)
					},
				}
			}
			if tt == "shared_analysis" {
				analyzer = sharedAnalyzer(t, tt)
			}
			if tt == "fatal_async" {
				analyzer, _ = New(Config{DisableAll: true, Enable: []string{"TESTO032"}})
			}

			if tt == "operation_ignore" {
				strict := true
				var err error
				analyzer, err = New(Config{DisableAll: true, Enable: []string{"TESTO029", "TESTO030", "TESTO031"}, Style: StyleConfig{
					Phases:     PhaseConfig{Strict: &strict},
					Actions:    []Symbol{{Package: tt, Function: "action"}, {Package: tt, Function: "receiverAction"}, {Package: tt + "/remote", Function: "*"}},
					Assertions: []Symbol{{Package: tt, Function: "verify"}},
					Ignore:     []Symbol{{Package: tt, Function: "ignored"}, {Package: tt + "/remote", Function: "Ignored"}},
				}})
				if err != nil {
					t.Fatal(err)
				}
			}
			if tt == "operation_patterns" {
				var err error
				analyzer, err = New(Config{DisableAll: true, Enable: []string{"TESTO029", "TESTO031"}})
				if err != nil {
					t.Fatal(err)
				}
				if err := analyzer.Flags.Set("style-config", `{"actions":[{"package":"operation_patterns/...","function":"*"},{"package":"operation_patterns","receiver":"Client","method":"*"}],"assertions":[{"package":"operation_patterns","function":"Check"}],"ignore":[{"package":"operation_patterns","receiver":"Client","method":"Close"}]}`); err != nil {
					t.Fatal(err)
				}
			}

			if tt == "header_no_hook" {
				include := false
				analyzer, _ = New(Config{DisableAll: true, Enable: []string{"TESTO028"}, Style: StyleConfig{Header: HeaderConfig{Required: [][]string{{"Tags"}}, IncludeBeforeEach: &include}}})
			}
			if tt == "assertions" {
				analyzer, _ = New(Config{DisableAll: true, Enable: []string{"TESTO031"}})
			}
			if strings.HasPrefix(tt, "phases_") {
				config := Config{DisableAll: true, Enable: []string{"TESTO030"}, Style: StyleConfig{Actions: []Symbol{{Package: tt, Function: "action"}}, Assertions: []Symbol{{Package: tt, Function: "verify"}}}}
				if tt == "phases_strict" {
					value := true
					config.Style.Phases.Strict = &value
				}
				analyzer, _ = New(config)
			}
			if tt == "step_coverage" {
				analyzer, _ = New(Config{DisableAll: true, Enable: []string{"TESTO029", "TESTO031"}, Style: StyleConfig{Actions: []Symbol{{Package: "step_coverage", Function: "action"}, {Package: "step_coverage/remote", Receiver: "Client", Method: "Send"}, {Package: "step_coverage/remote", Function: "Send"}}, Assertions: []Symbol{{Package: "step_coverage", Function: "verify"}}}})
			}
			if tt == "required_header" {
				analyzer, _ = New(Config{DisableAll: true, Enable: []string{"TESTO028"}, Style: StyleConfig{Header: HeaderConfig{Required: [][]string{{"Title", "Titlef"}, {"Tags"}}}}})
			}
			if tt == "header_config" {
				analyzer, _ = New(Config{Enable: []string{"TESTO025"}, Style: StyleConfig{Header: HeaderConfig{Methods: []string{"Title"}}}})
			}
			if tt == "style" {
				var err error
				analyzer, err = New(Config{Enable: []string{"TESTO025", "TESTO026"}})
				if err != nil {
					t.Fatal(err)
				}
			}
			if strings.HasPrefix(tt, "config_") {
				config := Config{DisableAll: true}
				switch tt {
				case "config_selection":
					config.Enable = []string{"TESTO006", "TESTO019", "TESTO021"}
				case "config_reverse":
					config.Enable = []string{"TESTO012", "TESTO018", "TESTO022"}
				}
				var err error
				analyzer, err = New(config)
				if err != nil {
					t.Fatal(err)
				}
			}
			if tt == "discovery" {
				// Observe suites with no declared methods through analysistest
				// diagnostics, without adding a public rule for empty suites.
				analyzer = &analysis.Analyzer{
					Name: "discoverytest",
					Doc:  "check discovered suite models and ordinary diagnostics",
					Run: func(p *analysis.Pass) (any, error) {
						for _, suite := range discovery.Suites(p) {
							if suite.TType == nil || suite.MethodSet == nil || suite.CasesByName == nil {
								t.Errorf("incomplete model for %s", suite.Type.Obj().Name())
							}
							p.Reportf(suite.Type.Obj().Pos(), "TESTO_DISCOVERY: suite %s", suite.Type.Obj().Name())
						}
						return run(p)
					},
				}
			}
			if tt == "run_discovery" || tt == "run_links" {
				analyzer = &analysis.Analyzer{
					Name: "rundiscoverytest",
					Doc:  "check discovered run models and ordinary diagnostics",
					Run: func(p *analysis.Pass) (any, error) {
						ctx := execution.NewContext(p)
						for _, call := range discovery.Runs(p, ctx.CallFacts(), ctx.Suites) {
							if call.SuiteType == nil || call.SuiteExpr != call.Call.Args[1] {
								t.Fatal("incomplete run model")
							}
							if tt == "run_links" {
								name := "unlinked"
								if call.Suite != nil {
									name = call.Suite.Type.Obj().Name()
								}
								p.Reportf(call.SuiteExpr.Pos(), "TESTO_RUN_LINK: %s", name)
								continue
							}
							name := "RunSuite"
							if call.Kind == model.RunSubSuite {
								name = "RunSubSuite"
							}
							p.Reportf(call.SuiteExpr.Pos(), "TESTO_RUN_DISCOVERY: %s %s", name, call.SuiteType)
						}
						return run(p)
					},
				}
			}
			if tt == "run_pipeline" {
				analyzer = &analysis.Analyzer{
					Name: "runpipelinetest",
					Doc:  "check suite and run rules together",
					Run: func(p *analysis.Pass) (any, error) {
						reportRun := func(ctx *execution.Context, call *model.Run) {
							ctx.Pass.Reportf(call.SuiteExpr.Pos(), "TESTO_RUN_PIPELINE: run")
							// The same diagnostic is also emitted by a suite rule.
							if named, ok := call.SuiteType.(*types.Named); ok && named.Obj().Name() == "Empty" {
								reporting.Reportf(ctx.Pass, "TESTO011", named.Obj().Pos(), "suite %q contains no tests", "Empty")
							}
						}
						reportOther := func(ctx *execution.Context, call *model.Run) {
							ctx.Pass.Reportf(call.SuiteExpr.Pos(), "TESTO_RUN_PIPELINE: other")
						}
						reportBeforeParallel := func(ctx *execution.Context, suite *model.Suite) {
							if suite.Type.Obj().Name() == "Parallel" {
								ctx.Pass.Reportf(suite.Type.Obj().Pos(), "TESTO_RUN_PIPELINE: before parallel")
							}
						}
						reportAfterParallel := func(ctx *execution.Context, suite *model.Suite) {
							if suite.Type.Obj().Name() == "Parallel" {
								ctx.Pass.Reportf(suite.Type.Obj().Pos(), "TESTO_RUN_PIPELINE: after parallel")
							}
						}
						selected := make(registry.Selection)
						for id := range registry.All() {
							selected[id] = true
						}
						all := rules.Build(selected, StyleConfig{}.internal())
						suiteChecks := append([]execution.SuiteCheck{execution.SuiteRule(reportBeforeParallel)}, all.Suites...)
						afterParallelChecks := append(all.AfterParallel, reportAfterParallel)
						// Register package and parallel checks twice to exercise the
						// same global deduplication used by suite and run rules.
						packageChecks := all.Packages
						packageChecks = append(packageChecks, all.Packages...)
						parallelChecks := all.Parallel
						parallelChecks = append(parallelChecks, all.Parallel...)
						checks := execution.RuleSet{
							Suites:        suiteChecks,
							Parallel:      parallelChecks,
							AfterParallel: afterParallelChecks,
							Runs:          []execution.RunRule{reportRun, reportRun, reportOther},
							Packages:      packageChecks,
						}
						var first []analysis.Diagnostic
						// Repeat the pass to check deterministic order and that
						// deduplication does not leak into the next invocation.
						for i := range 2 {
							var diagnostics []analysis.Diagnostic
							pass := *p
							pass.Report = func(d analysis.Diagnostic) { diagnostics = append(diagnostics, d) }
							if _, err := execution.Run(&pass, checks); err != nil {
								return nil, err
							}
							if i == 0 {
								first = diagnostics
							} else if !reflect.DeepEqual(first, diagnostics) {
								t.Error("pipeline diagnostics changed between invocations")
							}
						}
						var parallelOrder []string
						for _, d := range first {
							switch {
							case strings.HasPrefix(d.Message, "TESTO014:"):
								parallelOrder = append(parallelOrder, "TESTO014")
							case strings.HasPrefix(d.Message, "TESTO017:"):
								parallelOrder = append(parallelOrder, "TESTO017")
							case d.Message == "TESTO_RUN_PIPELINE: before parallel", d.Message == "TESTO_RUN_PIPELINE: after parallel":
								parallelOrder = append(parallelOrder, d.Message)
							}
						}
						wantParallelOrder := []string{"TESTO_RUN_PIPELINE: before parallel", "TESTO014", "TESTO017", "TESTO_RUN_PIPELINE: after parallel"}
						if !reflect.DeepEqual(parallelOrder, wantParallelOrder) {
							t.Errorf("parallel diagnostic order = %v, want %v", parallelOrder, wantParallelOrder)
						}
						// Selected groups keep the same diagnostics and order as the
						// complete pipeline; omitting parallel rules leaves all others.
						var wantPackages, wantParallel, wantWithoutParallel []analysis.Diagnostic
						for _, d := range first {
							if strings.HasPrefix(d.Message, "TESTO019:") || strings.HasPrefix(d.Message, "TESTO021:") {
								wantPackages = append(wantPackages, d)
							}
							if strings.HasPrefix(d.Message, "TESTO014:") || strings.HasPrefix(d.Message, "TESTO017:") {
								wantParallel = append(wantParallel, d)
							} else {
								wantWithoutParallel = append(wantWithoutParallel, d)
							}
						}
						withoutParallel := checks
						withoutParallel.Parallel = nil
						for _, selected := range []struct {
							name  string
							rules execution.RuleSet
							want  []analysis.Diagnostic
						}{
							{"packages only", execution.RuleSet{Packages: packageChecks}, wantPackages},
							{"parallel only", execution.RuleSet{Parallel: parallelChecks}, wantParallel},
							{"without parallel", withoutParallel, wantWithoutParallel},
							{"no rules", execution.RuleSet{}, nil},
						} {
							var diagnostics []analysis.Diagnostic
							pass := *p
							pass.Report = func(d analysis.Diagnostic) { diagnostics = append(diagnostics, d) }
							if _, err := execution.Run(&pass, selected.rules); err != nil {
								return nil, err
							}
							if !reflect.DeepEqual(diagnostics, selected.want) {
								t.Errorf("%s diagnostics = %v, want %v", selected.name, diagnostics, selected.want)
							}
						}
						for _, d := range first {
							p.Report(d)
						}
						return nil, nil
					},
				}
			}
			if analyzer == Analyzer {
				wrapped := *analyzer
				wrapped.Run = func(p *analysis.Pass) (any, error) {
					pass := *p
					pass.Report = func(d analysis.Diagnostic) {
						id, _, _ := strings.Cut(d.Message, ": ")
						meta, ok := registry.Lookup(registry.ID(id))
						if !ok || d.Category != id || d.URL != meta.DocURL ||
							!strings.HasSuffix(d.Message, " ("+d.URL+")") || strings.Count(d.Message, d.URL) != 1 || strings.Count(d.Message, id+": ") != 1 {
							t.Errorf("diagnostic metadata: Category=%q URL=%q for %s", d.Category, d.URL, id)
						}
						p.Report(d)
					}
					return run(&pass)
				}
				analyzer = &wrapped
			}
			results := analysistest.Run(t, analysistest.TestData(), analyzer, tt)
			if tt == "shared_analysis" && !t.Failed() {
				if len(results) != 1 {
					t.Fatalf("got %d results, want 1", len(results))
				}
				action := results[0].Action
				checkSharedDiagnostics(t, action.Package.Fset, action.Diagnostics)
			}
		})
	}
}
