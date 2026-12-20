package analyzer

import "golang.org/x/tools/go/analysis"

var Analyzer = &analysis.Analyzer{
	Name: "testolint",
	Doc:  "check testo usage",
	Run:  run,
}

func run(p *analysis.Pass) (any, error) {
	selected, err := resolveConfig(Config{})
	if err != nil {
		return nil, err
	}
	return runSelected(p, selected)
}

// runWithRules shares call facts and diagnostic deduplication across all rule
// groups. All state belongs to this invocation.
func runWithRules(p *analysis.Pass, rules ruleSet) (any, error) {
	if len(rules.suites)+len(rules.parallel)+len(rules.afterParallel)+len(rules.runs)+len(rules.packages) == 0 {
		return nil, nil
	}
	emit, err := directiveReporter(p)
	if err != nil {
		return nil, err
	}
	pass := *p
	pass.Report = deduplicatingReporter(emit)
	executeRules(newAnalysisContext(&pass, defaultBuilders()), rules)
	return nil, nil
}

func executeRules(ctx *analysisContext, rules ruleSet) {
	pass := ctx.pass
	if len(rules.suites)+len(rules.parallel)+len(rules.afterParallel) > 0 {
		checks := make([]suiteRule, len(rules.suites))
		for i, factory := range rules.suites {
			checks[i] = factory.bind(ctx)
		}
		for _, suite := range ctx.suites() {
			for _, rule := range checks {
				rule(pass, suite)
			}
			if len(rules.parallel) > 0 {
				if model := buildParallelModel(pass, suite); model != nil {
					for _, rule := range rules.parallel {
						rule(pass, model)
					}
				}
			}
			for _, rule := range rules.afterParallel {
				rule(pass, suite)
			}
		}
	}
	if len(rules.runs) > 0 {
		for _, call := range ctx.runs() {
			for _, rule := range rules.runs {
				rule(pass, call)
			}
		}
	}
	for _, rule := range rules.packages {
		rule(ctx)
	}
}
