package execution

import (
	"github.com/nashabanov/testolint/internal/model"
	"github.com/nashabanov/testolint/internal/registry"
)

type SuiteRule func(*Context, *model.Suite)

type RunRule func(*Context, *model.Run)

// PackageRule checks package-wide calls and may reuse discovered suites.
type PackageRule func(*Context)

// Bind stateful suite checks once per package, even when a rule set is reused.
type SuiteCheck interface {
	bind() SuiteRule
}

func (check SuiteRule) bind() SuiteRule { return check }

type SuiteFactory func() SuiteRule

func (factory SuiteFactory) bind() SuiteRule { return factory() }

type ParallelRule func(*Context, *ParallelModel)

type RuleSet struct {
	Selected registry.Selection
	Suites   []SuiteCheck
	Parallel []ParallelRule
	// Final suite checks retain their reporting order after parallel checks.
	AfterParallel []SuiteRule
	Runs          []RunRule
	Packages      []PackageRule
}

func (r RuleSet) Empty() bool {
	return len(r.Suites)+len(r.Parallel)+len(r.AfterParallel)+len(r.Runs)+len(r.Packages) == 0
}
