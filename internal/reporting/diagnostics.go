package reporting

import (
	"fmt"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/registry"
)

// Reportf accepts a message without the diagnostic ID prefix.
func Reportf(p *analysis.Pass, id registry.ID, pos token.Pos, format string, args ...any) {
	Report(p, id, analysis.Diagnostic{Pos: pos, Message: fmt.Sprintf(format, args...)})
}

// Report assigns the registry identity while preserving ranges, related locations
// and suggested fixes. Unknown IDs indicate a programming error.
func Report(p *analysis.Pass, id registry.ID, diagnostic analysis.Diagnostic) {
	meta, ok := registry.Lookup(id)
	if !ok {
		panic(fmt.Sprintf("testolint: unknown diagnostic ID %q", id))
	}
	diagnostic.Message = string(id) + ": " + diagnostic.Message + " (" + meta.DocURL + ")"
	diagnostic.Category = string(id)
	diagnostic.URL = meta.DocURL
	p.Report(diagnostic)
}
