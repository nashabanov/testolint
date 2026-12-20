// Package rules binds selected IDs to their checkers in reporting order.
package rules

import (
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/registry"
	"github.com/nashabanov/testolint/internal/rules/allure"
	"github.com/nashabanov/testolint/internal/rules/construction"
	"github.com/nashabanov/testolint/internal/rules/parallel"
	"github.com/nashabanov/testolint/internal/rules/runner"
	"github.com/nashabanov/testolint/internal/rules/safety"
	"github.com/nashabanov/testolint/internal/rules/suite"
)

// Each checker appears once, even when it emits multiple diagnostic IDs. The
// order within each execution group preserves the existing reporting order.
type ruleRegistration struct {
	ids           []registry.ID
	suite         execution.SuiteRule
	configured    func(allure.Config, registry.Selection) execution.SuiteCheck
	parallel      execution.ParallelRule
	afterParallel execution.SuiteRule
	run           execution.RunRule
	packageCheck  execution.PackageRule
}

var registrations = []ruleRegistration{
	{ids: []registry.ID{"TESTO029", "TESTO030", "TESTO031"}, configured: allure.StepCoverage},
	{ids: []registry.ID{"TESTO028"}, configured: allure.RequiredHeader},
	{ids: []registry.ID{"TESTO001"}, suite: suite.CheckTestSignature},
	{ids: []registry.ID{"TESTO002"}, suite: suite.CheckHookSignature},
	{ids: []registry.ID{"TESTO003"}, suite: suite.CheckMissingCaseProvider},
	{ids: []registry.ID{"TESTO004"}, suite: suite.CheckCaseTypeMismatch},
	{ids: []registry.ID{"TESTO005"}, suite: suite.CheckCasesSignature},
	{ids: []registry.ID{"TESTO006"}, suite: suite.CheckOrphanCasesProvider},
	{ids: []registry.ID{"TESTO007"}, suite: suite.CheckMalformedTestName},
	{ids: []registry.ID{"TESTO008"}, suite: suite.CheckMalformedCasesName},
	{ids: []registry.ID{"TESTO009"}, suite: suite.CheckUnexportedParamField},
	{ids: []registry.ID{"TESTO010"}, suite: suite.CheckEmptyCases},
	{ids: []registry.ID{"TESTO011"}, suite: suite.CheckEmptySuite},
	{ids: []registry.ID{"TESTO027"}, packageCheck: safety.CheckSleep},
	{ids: []registry.ID{"TESTO032"}, packageCheck: safety.CheckFatal},
	{ids: []registry.ID{"TESTO014"}, parallel: parallel.CheckSharedBeforeEachWrite},
	{ids: []registry.ID{"TESTO015"}, parallel: parallel.CheckSharedFixtureCleanup},
	{ids: []registry.ID{"TESTO016"}, parallel: parallel.CheckSharedTestContext},
	{ids: []registry.ID{"TESTO017"}, parallel: parallel.CheckDuplicateParallelLifecycle},
	{ids: []registry.ID{"TESTO020"}, afterParallel: runner.CheckPrematureTeardown},
	{ids: []registry.ID{"TESTO012"}, run: runner.CheckNilSuite},
	{ids: []registry.ID{"TESTO013"}, run: runner.CheckRecursiveSubSuite},
	{ids: []registry.ID{"TESTO023"}, run: runner.CheckProviderBeforeEachDependency},
	{ids: []registry.ID{"TESTO018", "TESTO019"}, packageCheck: safety.CheckExecutionSafety},
	{ids: []registry.ID{"TESTO021", "TESTO022"}, packageCheck: construction.CheckConstruction},
	{ids: []registry.ID{"TESTO024"}, packageCheck: construction.CheckPluginParentNil},
	{ids: []registry.ID{"TESTO025", "TESTO026"}, configured: allure.StyleSpacing},
}

// Build schedules each selected checker once, retaining the full selection
// so reporting can filter individual IDs emitted by a shared checker.
func Build(selected registry.Selection, style allure.Config) execution.RuleSet {
	rules := execution.RuleSet{Selected: selected}
	for _, registration := range registrations {
		if !selected.Any(registration.ids) {
			continue
		}
		if registration.suite != nil {
			rules.Suites = append(rules.Suites, registration.suite)
		} else if registration.configured != nil {
			rules.Suites = append(rules.Suites, registration.configured(style, selected))
		}
		if registration.parallel != nil {
			rules.Parallel = append(rules.Parallel, registration.parallel)
		}
		if registration.afterParallel != nil {
			rules.AfterParallel = append(rules.AfterParallel, registration.afterParallel)
		}
		if registration.run != nil {
			rules.Runs = append(rules.Runs, registration.run)
		}
		if registration.packageCheck != nil {
			rules.Packages = append(rules.Packages, registration.packageCheck)
		}
	}
	return rules
}
