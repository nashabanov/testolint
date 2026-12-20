// Package execution schedules rule groups and shares package-local analysis data.
package execution

import (
	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/reporting"
)

// Run shares call facts and diagnostic deduplication across all rule
// groups. All state belongs to this invocation.
func Run(p *analysis.Pass, rules RuleSet) (any, error) {
	return defaultBuilders().Run(p, rules)
}

// Run uses the supplied package data builders for this invocation.
func (build Builders) Run(p *analysis.Pass, rules RuleSet) (any, error) {
	if rules.Empty() {
		return nil, nil
	}
	reporter, err := reporting.New(p, rules.Selected)
	if err != nil {
		return nil, err
	}
	pass := *p
	pass.Report = reporter.Report
	executeRules(&Context{Pass: &pass, build: build}, rules)
	return nil, nil
}

func executeRules(ctx *Context, rules RuleSet) {
	if len(rules.Suites)+len(rules.Parallel)+len(rules.AfterParallel) > 0 {
		checks := make([]SuiteRule, len(rules.Suites))
		for i, factory := range rules.Suites {
			checks[i] = factory.bind()
		}
		for _, suite := range ctx.Suites() {
			for _, rule := range checks {
				rule(ctx, suite)
			}
			if len(rules.Parallel) > 0 {
				if model := buildParallelModel(ctx.Pass, suite); model != nil {
					for _, rule := range rules.Parallel {
						rule(ctx, model)
					}
				}
			}
			for _, rule := range rules.AfterParallel {
				rule(ctx, suite)
			}
		}
	}
	if len(rules.Runs) > 0 {
		for _, call := range ctx.Runs() {
			for _, rule := range rules.Runs {
				rule(ctx, call)
			}
		}
	}
	for _, rule := range rules.Packages {
		rule(ctx)
	}
}
