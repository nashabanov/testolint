package analyzer

import (
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/registry"
)

// Each checker appears once, even when it emits multiple diagnostic IDs. The
// order within each execution group preserves the existing reporting order.
type ruleRegistration struct {
	ids           []registry.ID
	suite         execution.SuiteRule
	configured    func(StyleConfig, registry.Selection) execution.SuiteCheck
	parallel      execution.ParallelRule
	afterParallel execution.SuiteRule
	run           execution.RunRule
	packageCheck  execution.PackageRule
}

var registrations = []ruleRegistration{
	{ids: []registry.ID{"TESTO029", "TESTO030", "TESTO031"}, configured: stepCoverage},
	{ids: []registry.ID{"TESTO028"}, configured: requiredHeader},
	{ids: []registry.ID{"TESTO001"}, suite: checkTestSignature},
	{ids: []registry.ID{"TESTO002"}, suite: checkHookSignature},
	{ids: []registry.ID{"TESTO003"}, suite: checkMissingCaseProvider},
	{ids: []registry.ID{"TESTO004"}, suite: checkCaseTypeMismatch},
	{ids: []registry.ID{"TESTO005"}, suite: checkCasesSignature},
	{ids: []registry.ID{"TESTO006"}, suite: checkOrphanCasesProvider},
	{ids: []registry.ID{"TESTO007"}, suite: checkMalformedTestName},
	{ids: []registry.ID{"TESTO008"}, suite: checkMalformedCasesName},
	{ids: []registry.ID{"TESTO009"}, suite: checkUnexportedParamField},
	{ids: []registry.ID{"TESTO010"}, suite: checkEmptyCases},
	{ids: []registry.ID{"TESTO011"}, suite: checkEmptySuite},
	{ids: []registry.ID{"TESTO027"}, packageCheck: checkSleep},
	{ids: []registry.ID{"TESTO032"}, packageCheck: checkFatal},
	{ids: []registry.ID{"TESTO014"}, parallel: checkSharedBeforeEachWrite},
	{ids: []registry.ID{"TESTO015"}, parallel: checkSharedFixtureCleanup},
	{ids: []registry.ID{"TESTO016"}, parallel: checkSharedTestContext},
	{ids: []registry.ID{"TESTO017"}, parallel: checkDuplicateParallelLifecycle},
	{ids: []registry.ID{"TESTO020"}, afterParallel: checkPrematureTeardown},
	{ids: []registry.ID{"TESTO012"}, run: checkNilSuite},
	{ids: []registry.ID{"TESTO013"}, run: checkRecursiveSubSuite},
	{ids: []registry.ID{"TESTO023"}, run: checkProviderBeforeEachDependency},
	{ids: []registry.ID{"TESTO018", "TESTO019"}, packageCheck: checkExecutionSafety},
	{ids: []registry.ID{"TESTO021", "TESTO022"}, packageCheck: checkConstruction},
	{ids: []registry.ID{"TESTO024"}, packageCheck: checkPluginParentNil},
	{ids: []registry.ID{"TESTO025", "TESTO026"}, configured: styleSpacing},
}

func selectedRulesWithStyle(selected registry.Selection, style StyleConfig) execution.RuleSet {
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
