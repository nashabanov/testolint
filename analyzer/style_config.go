package analyzer

import (
	"slices"

	"github.com/nashabanov/testolint/internal/rules/allure"
)

// StyleConfig configures optional style rules without enabling them.
type StyleConfig struct {
	Phases     PhaseConfig  `json:"phases"`
	Header     HeaderConfig `json:"header"`
	Actions    []Symbol     `json:"actions"`
	Ignore     []Symbol     `json:"ignore"`
	Assertions []Symbol     `json:"assertions"`
}

// HeaderConfig is shared by header formatting and required metadata checks.
// Nil Methods preserves the built-in set; an empty list disables metadata
// recognition. Parallel remains a formatting header element.
type HeaderConfig struct {
	Methods           []string   `json:"methods"`
	Required          [][]string `json:"required"`
	IncludeBeforeEach *bool      `json:"include-before-each"`
}

func (h HeaderConfig) clone() HeaderConfig {
	h.Methods = slices.Clone(h.Methods)
	h.Required = slices.Clone(h.Required)
	for i := range h.Required {
		h.Required[i] = slices.Clone(h.Required[i])
	}
	if h.IncludeBeforeEach != nil {
		value := *h.IncludeBeforeEach
		h.IncludeBeforeEach = &value
	}
	return h
}

// PhaseConfig controls TESTO030; nil Strict means false.
type PhaseConfig struct {
	Strict *bool `json:"strict"`
}

// Symbol identifies either a package function or a method on a declared type.
// Pointer and value receivers have the same identity.
type Symbol struct {
	Package  string `json:"package"`
	Function string `json:"function"`
	Receiver string `json:"receiver"`
	Method   string `json:"method"`
}

func (s StyleConfig) internal() allure.Config {
	return allure.Config{
		Header:     allure.HeaderConfig(s.Header),
		Strict:     s.Phases.Strict != nil && *s.Phases.Strict,
		Actions:    operationSymbols(s.Actions),
		Assertions: operationSymbols(s.Assertions),
		Ignore:     operationSymbols(s.Ignore),
	}
}

func operationSymbols(src []Symbol) []allure.Symbol {
	dst := make([]allure.Symbol, len(src))
	for i, symbol := range src {
		dst[i] = allure.Symbol(symbol)
	}
	return dst
}
