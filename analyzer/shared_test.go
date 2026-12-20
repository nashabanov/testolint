package analyzer

import (
	"go/token"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func sharedAnalyzer(t testing.TB, pkg string) *analysis.Analyzer {
	t.Helper()
	a, err := New(Config{
		DisableAll: true,
		Enable:     []string{"TESTO027", "TESTO029", "TESTO030", "TESTO031", "TESTO032"},
		Style: StyleConfig{
			Actions:    []Symbol{{Package: pkg, Function: "action"}},
			Assertions: []Symbol{{Package: pkg, Function: "verify"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// Check emission order and related locations in addition to the fixture's
// primary diagnostics. The same helper has synchronous and async callers.
func checkSharedDiagnostics(t *testing.T, fset *token.FileSet, diagnostics []analysis.Diagnostic) {
	t.Helper()
	want := []struct {
		id           string
		relatedLines []int
	}{
		{"TESTO030", nil},
		{"TESTO029", []int{20}},
		{"TESTO031", []int{21}},
		{"TESTO027", []int{26}},
		{"TESTO032", []int{28, 22}},
	}
	if len(diagnostics) != len(want) {
		t.Fatalf("got %d diagnostics, want %d", len(diagnostics), len(want))
	}
	for i, d := range diagnostics {
		var lines []int
		for _, r := range d.Related {
			lines = append(lines, fset.Position(r.Pos).Line)
		}
		if d.Category != want[i].id || !slices.Equal(lines, want[i].relatedLines) {
			t.Errorf("diagnostic %d: got %s related %v, want %s related %v", i, d.Category, lines, want[i].id, want[i].relatedLines)
		}
	}
}
