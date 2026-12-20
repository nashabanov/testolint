package allure

import (
	"fmt"
	"slices"
)

// Config holds style settings after the analyzer resolves flag overrides.
type Config struct {
	Strict                      bool
	Header                      HeaderConfig
	Actions, Assertions, Ignore []Symbol
}

type HeaderConfig struct {
	Methods           []string
	Required          [][]string
	IncludeBeforeEach *bool
}

func (config Config) Validate() error {
	if err := config.Header.validate(); err != nil {
		return err
	}
	seen := map[Symbol]bool{}
	groups := [][]Symbol{config.Actions, config.Assertions, config.Ignore}
	for _, symbols := range groups {
		for _, symbol := range symbols {
			if err := symbol.validate(); err != nil {
				return err
			}
			if seen[symbol] {
				return fmt.Errorf("testolint: duplicate or conflicting operation: %+v", symbol)
			}
			seen[symbol] = true
		}
	}
	for i, left := range groups {
		for j := i + 1; j < len(groups); j++ {
			for _, a := range left {
				for _, b := range groups[j] {
					if a.specificity() == b.specificity() && symbolsOverlap(a, b) {
						return fmt.Errorf("testolint: conflicting operation patterns: %+v and %+v", a, b)
					}
				}
			}
		}
	}
	return nil
}

var defaultHeaderMethods = []string{"Title", "Titlef", "Tags", "Description", "Descriptionf", "ID", "Labels", "Links", "Owner", "Severity", "Epic", "Feature", "Story", "Parameters", "Flaky", "Muted", "Known"}

func (h HeaderConfig) methods() []string {
	if h.Methods == nil {
		return defaultHeaderMethods
	}
	return h.Methods
}

func (h HeaderConfig) validate() error {
	seen := map[string]bool{}
	for _, name := range h.methods() {
		if !slices.Contains(defaultHeaderMethods, name) {
			return fmt.Errorf("testolint: unknown header method %q", name)
		}
		if seen[name] {
			return fmt.Errorf("testolint: duplicate header method %q", name)
		}
		seen[name] = true
	}
	for _, group := range h.Required {
		if len(group) == 0 {
			return fmt.Errorf("testolint: required header group must not be empty")
		}
		members := map[string]bool{}
		for _, name := range group {
			if !seen[name] {
				return fmt.Errorf("testolint: required header method %q is not recognized", name)
			}
			if members[name] {
				return fmt.Errorf("testolint: duplicate required header method %q", name)
			}
			members[name] = true
		}
	}
	return nil
}
