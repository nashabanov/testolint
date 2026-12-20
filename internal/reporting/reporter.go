// Package reporting formats and routes diagnostics for one analysis pass.
package reporting

import (
	"go/token"
	"reflect"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/registry"
)

type diagnosticKey struct {
	pos     token.Pos
	message string
}

// Reporter belongs to a single package analysis. All rule groups share it.
type Reporter struct {
	fset     *token.FileSet
	selected map[registry.ID]bool
	ignored  map[suppression]bool
	seen     map[diagnosticKey][]analysis.Diagnostic
	emit     func(analysis.Diagnostic)
}

// New validates all directives before any rule runs. A nil selection allows
// every diagnostic, including custom diagnostics in standalone pipelines.
func New(p *analysis.Pass, selected map[registry.ID]bool) (*Reporter, error) {
	ignored, err := directives(p)
	if err != nil {
		return nil, err
	}
	return &Reporter{fset: p.Fset, selected: selected, ignored: ignored, emit: p.Report}, nil
}

// Report keeps the first occurrence of each complete diagnostic. Differences
// in range, related locations or suggested fixes must survive deduplication.
func (r *Reporter) Report(d analysis.Diagnostic) {
	id := registry.ID(d.Category)
	if r.selected != nil && !r.selected[id] {
		return
	}
	if len(r.ignored) > 0 {
		if file := r.fset.File(d.Pos); file != nil {
			line := file.PositionFor(d.Pos, false).Line
			if r.ignored[suppression{file, line, ""}] || r.ignored[suppression{file, line, id}] {
				return
			}
		}
	}
	k := diagnosticKey{d.Pos, d.Message}
	for _, previous := range r.seen[k] {
		if reflect.DeepEqual(previous, d) {
			return
		}
	}
	if r.seen == nil {
		r.seen = make(map[diagnosticKey][]analysis.Diagnostic)
	}
	r.seen[k] = append(r.seen[k], d)
	r.emit(d)
}
