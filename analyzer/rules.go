package analyzer

import "golang.org/x/tools/go/analysis"

type suiteRule func(*analysis.Pass, *suite)

type runRule func(*analysis.Pass, *runCall)

// packageRule checks package-wide calls and may reuse discovered suites.
type packageRule func(*analysisContext)

// Bind stateful suite checks once per package, even when a rule set is reused.
type suiteCheck interface {
	bind(*analysisContext) suiteRule
}

func (check suiteRule) bind(*analysisContext) suiteRule { return check }

type suiteFactory func(*analysisContext) suiteRule

func (factory suiteFactory) bind(ctx *analysisContext) suiteRule { return factory(ctx) }

type parallelRule func(*analysis.Pass, *parallelModel)

type ruleSet struct {
	suites   []suiteCheck
	parallel []parallelRule
	// Final suite checks retain their reporting order after parallel checks.
	afterParallel []suiteRule
	runs          []runRule
	packages      []packageRule
}
