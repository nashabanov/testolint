package analyzer

import (
	"fmt"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/registry"
	"github.com/nashabanov/testolint/internal/rules"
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
		return runConfig(p, config)
	}
	return a, nil
}

func resolveConfig(config Config) (execution.RuleSet, error) {
	style := config.Style.internal()
	if err := style.Validate(); err != nil {
		return execution.RuleSet{}, err
	}
	selected, err := registry.Select(config.DisableAll, config.Enable, config.Disable)
	if err != nil {
		return execution.RuleSet{}, err
	}
	return rules.Build(selected, style), nil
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
