package allure

import (
	"fmt"
	"go/token"
	"strings"

	"github.com/nashabanov/testolint/internal/calls"
)

// Symbol also accepts wildcard patterns for configured operations.
type Symbol calls.Symbol

func (s Symbol) validate() error {
	if s.Package == "" || strings.Contains(strings.TrimSuffix(s.Package, "/..."), "*") || strings.Contains(strings.TrimSuffix(s.Package, "/..."), "...") || (s.Function == "") == (s.Method == "") ||
		(s.Function != "" && (s.Receiver != "" || !operationIdentifier(s.Function))) ||
		(s.Method != "" && (!operationIdentifier(s.Receiver) || !operationIdentifier(s.Method))) {
		return fmt.Errorf("testolint: operation must specify package/function or package/receiver/method: %+v", s)
	}
	return nil
}

func operationIdentifier(s string) bool { return s == "*" || token.IsIdentifier(s) }

// Exact symbols outrank patterns. Within patterns, more constrained fields win.
func (s Symbol) specificity() int {
	if !strings.HasSuffix(s.Package, "/...") && s.Function != "*" && s.Receiver != "*" && s.Method != "*" {
		return 100
	}
	score := 0
	if !strings.HasSuffix(s.Package, "/...") {
		score += 4
	}
	if s.Receiver != "" && s.Receiver != "*" {
		score += 2
	}
	if s.Function != "" && s.Function != "*" || s.Method != "" && s.Method != "*" {
		score++
	}
	return score
}

func (s Symbol) matches(other Symbol) bool {
	pkg := s.Package == other.Package
	if root, ok := strings.CutSuffix(s.Package, "/..."); ok {
		pkg = other.Package == root || strings.HasPrefix(other.Package, root+"/")
	}
	match := func(a, b string) bool { return a == b || a == "*" && b != "" }
	return pkg && match(s.Function, other.Function) && match(s.Receiver, other.Receiver) && match(s.Method, other.Method)
}
func symbolsOverlap(a, b Symbol) bool {
	candidate := a
	// A shared package must be at the deeper root. Choosing only b's root
	// misses intersections when a is the narrower subtree.
	candidate.Package = strings.TrimSuffix(a.Package, "/...")
	if root := strings.TrimSuffix(b.Package, "/..."); len(root) > len(candidate.Package) {
		candidate.Package = root
	}
	if candidate.Function == "*" {
		candidate.Function = b.Function
	}
	if candidate.Receiver == "*" {
		candidate.Receiver = b.Receiver
	}
	if candidate.Method == "*" {
		candidate.Method = b.Method
	}
	return a.matches(candidate) && b.matches(candidate)
}
