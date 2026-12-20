// Package registry provides rule metadata shared by configuration and reporting.
package registry

import (
	"iter"
	"maps"
)

type ID string

type Class string

const (
	Correctness Class = "correctness"
	Policy      Class = "policy"
	Style       Class = "style"
)

type Meta struct {
	Name            string
	Class           Class
	EnableByDefault bool
	DocURL          string
}

// Existing correctness and policy rules are enabled by default. Class does not
// determine enablement. Each rule links to its own documentation page.
var metadata = map[ID]Meta{
	"TESTO032": {Name: "fatal-in-goroutine", Class: Correctness, DocURL: ruleDocURL + "/TESTO032.md"},
	"TESTO030": {Name: "test-phase-order", Class: Style, DocURL: ruleDocURL + "/TESTO030.md"},
	"TESTO029": {Name: "unreported-action", Class: Style, DocURL: ruleDocURL + "/TESTO029.md"},
	"TESTO031": {Name: "assert-inside-step", Class: Style, DocURL: ruleDocURL + "/TESTO031.md"},
	"TESTO028": {Name: "required-test-header", Class: Style, DocURL: ruleDocURL + "/TESTO028.md"},
	"TESTO001": {Name: "test-signature", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO001.md"},
	"TESTO002": {Name: "hook-signature", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO002.md"},
	"TESTO003": {Name: "missing-case-provider", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO003.md"},
	"TESTO004": {Name: "case-type-mismatch", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO004.md"},
	"TESTO005": {Name: "cases-signature", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO005.md"},
	"TESTO006": {Name: "orphan-cases-provider", Class: Policy, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO006.md"},
	"TESTO007": {Name: "test-name", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO007.md"},
	"TESTO008": {Name: "cases-name", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO008.md"},
	"TESTO009": {Name: "unexported-param-field", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO009.md"},
	"TESTO010": {Name: "empty-cases", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO010.md"},
	"TESTO011": {Name: "empty-suite", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO011.md"},
	"TESTO012": {Name: "nil-suite", Class: Policy, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO012.md"},
	"TESTO013": {Name: "recursive-subsuite", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO013.md"},
	"TESTO014": {Name: "shared-before-each-write", Class: Policy, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO014.md"},
	"TESTO015": {Name: "shared-fixture-cleanup", Class: Policy, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO015.md"},
	"TESTO016": {Name: "shared-test-context", Class: Policy, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO016.md"},
	"TESTO017": {Name: "duplicate-parallel-lifecycle", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO017.md"},
	"TESTO018": {Name: "run-during-cleanup", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO018.md"},
	"TESTO019": {Name: "nil-callback", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO019.md"},
	"TESTO020": {Name: "premature-teardown", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO020.md"},
	"TESTO021": {Name: "construction-field", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO021.md"},
	"TESTO022": {Name: "construction-cycle", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO022.md"},
	"TESTO023": {Name: "provider-before-each", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO023.md"},
	"TESTO024": {Name: "plugin-parent-nil", Class: Correctness, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO024.md"},
	"TESTO025": {Name: "blank-after-header", Class: Style, DocURL: ruleDocURL + "/TESTO025.md"},
	"TESTO026": {Name: "blank-between-steps", Class: Style, DocURL: ruleDocURL + "/TESTO026.md"},
	"TESTO027": {Name: "no-sleep", Class: Policy, EnableByDefault: true, DocURL: ruleDocURL + "/TESTO027.md"},
}

const ruleDocURL = "https://github.com/nashabanov/testolint/blob/main/docs/rules"

func Lookup(id ID) (Meta, bool) {
	meta, ok := metadata[id]
	return meta, ok
}

func All() iter.Seq2[ID, Meta] { return maps.All(metadata) }

func Len() int { return len(metadata) }
