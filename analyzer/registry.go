package analyzer

import "github.com/nashabanov/testolint/internal/registry"

// Each checker appears once, even when it emits multiple diagnostic IDs. The
// order within each execution group preserves the existing reporting order.
type ruleRegistration struct {
	ids           []registry.ID
	suite         suiteRule
	configured    func(StyleConfig, map[registry.ID]bool) suiteFactory
	parallel      parallelRule
	afterParallel suiteRule
	run           runRule
	packageCheck  packageRule
}

var registrations = []ruleRegistration{
	{ids: []registry.ID{"TESTO029", "TESTO030", "TESTO031"}, configured: stepCoverage},
	{ids: []registry.ID{"TESTO028"}, suite: checkRequiredHeader},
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
	{ids: []registry.ID{"TESTO025", "TESTO026"}, suite: checkStyle},
}
