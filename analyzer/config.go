package analyzer

import (
	"fmt"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/registry"
)

// Config selects diagnostics independently of checker execution. The zero value
// uses registry defaults. DisableAll starts with no enabled rules; Enable and
// Disable then apply explicit selections. Overlapping or duplicate IDs are errors.
type Config struct {
	Style      StyleConfig `json:"style"`
	DisableAll bool        `json:"disable-all"`
	Enable     []string    `json:"enable"`
	Disable    []string    `json:"disable"`
}

// New creates an independent analyzer with validated configuration and CLI flags.
// Neither config slices nor mutable flags are shared with another instance or
// the default Analyzer. Flags must be configured before analysis starts.
func New(config Config) (*analysis.Analyzer, error) {
	if config.Style.Phases.Strict != nil {
		value := *config.Style.Phases.Strict
		config.Style.Phases.Strict = &value
	}
	config.Style.Header = config.Style.Header.clone()
	config.Style.Ignore = append([]Symbol(nil), config.Style.Ignore...)
	config.Style.Actions = append([]Symbol(nil), config.Style.Actions...)
	config.Style.Assertions = append([]Symbol(nil), config.Style.Assertions...)
	config.Enable = append([]string(nil), config.Enable...)
	config.Disable = append([]string(nil), config.Disable...)
	if _, err := resolveConfig(config); err != nil {
		return nil, err
	}
	a := &analysis.Analyzer{Name: Analyzer.Name, Doc: Analyzer.Doc}
	styleFlags := &styleFlags{config: &config}
	a.Flags.Var(&styleJSONFlag{state: styleFlags}, "style-config", "style settings as a JSON object")
	a.Flags.Var(&phaseStrictFlag{state: styleFlags}, "phase-order-strict", "require a single Action then Assert sequence for TESTO030")
	a.Flags.BoolVar(&config.DisableAll, "disable-all", config.DisableAll, "start with all rules disabled; enable selected IDs with -enable")
	a.Flags.Var(&selectionFlag{config: &config, enable: true}, "enable", "enable comma-separated rule IDs (for example TESTO006,TESTO019)")
	a.Flags.Var(&selectionFlag{config: &config}, "disable", "disable comma-separated rule IDs (must not overlap -enable)")
	a.Run = func(p *analysis.Pass) (any, error) {
		selected, err := resolveConfig(config)
		if err != nil {
			return nil, err
		}
		return runSelectedWithStyle(p, selected, config.Style)
	}
	return a, nil
}

func resolveConfig(config Config) (registry.Selection, error) {
	if err := config.Style.Header.validate(); err != nil {
		return nil, err
	}
	seen := map[Symbol]bool{}
	for _, symbols := range [][]Symbol{config.Style.Actions, config.Style.Assertions, config.Style.Ignore} {
		for _, symbol := range symbols {
			if err := symbol.validate(); err != nil {
				return nil, err
			}
			if seen[symbol] {
				return nil, fmt.Errorf("testolint: duplicate or conflicting operation: %+v", symbol)
			}
			seen[symbol] = true
		}
	}
	groups := [][]Symbol{config.Style.Actions, config.Style.Assertions, config.Style.Ignore}
	for i, left := range groups {
		for j := i + 1; j < len(groups); j++ {
			for _, a := range left {
				for _, b := range groups[j] {
					if a.specificity() == b.specificity() && symbolsOverlap(a, b) {
						return nil, fmt.Errorf("testolint: conflicting operation patterns: %+v and %+v", a, b)
					}
				}
			}
		}
	}
	return registry.Select(config.DisableAll, config.Enable, config.Disable)
}

type selectionFlag struct {
	config *Config
	enable bool
	set    bool
}

func (f *selectionFlag) String() string {
	if f.config == nil {
		return ""
	}
	if f.enable {
		return strings.Join(f.config.Enable, ",")
	}
	return strings.Join(f.config.Disable, ",")
}

func (f *selectionFlag) Set(value string) error {
	if f.set {
		return fmt.Errorf("testolint: selection flags may only be set once; combine IDs in one comma-separated list")
	}
	var ids []string
	if value != "" {
		ids = strings.Split(value, ",")
		for i := range ids {
			ids[i] = strings.TrimSpace(ids[i])
		}
	}
	candidate := *f.config
	if f.enable {
		candidate.Enable = ids
	} else {
		candidate.Disable = ids
	}
	if _, err := resolveConfig(candidate); err != nil {
		return err
	}
	*f.config = candidate
	f.set = true
	return nil
}

func runSelected(p *analysis.Pass, selected registry.Selection) (any, error) {
	return runSelectedWithStyle(p, selected, StyleConfig{})
}

func runSelectedWithStyle(p *analysis.Pass, selected registry.Selection, style StyleConfig) (any, error) {
	return execution.Run(p, selectedRulesWithStyle(selected, style))
}

func selectedRules(selected registry.Selection) execution.RuleSet {
	return selectedRulesWithStyle(selected, StyleConfig{})
}
