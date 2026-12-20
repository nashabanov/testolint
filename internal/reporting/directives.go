package reporting

import (
	"bytes"
	"fmt"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/registry"
)

type suppression struct {
	file *token.File
	line int
	id   registry.ID // Empty matches every rule.
}

func directives(p *analysis.Pass) (map[suppression]bool, error) {
	var ignored map[suppression]bool
	for _, syntax := range p.Files {
		var source []byte
		for _, group := range syntax.Comments {
			for _, comment := range group.List {
				if !strings.HasPrefix(comment.Text, "//testolint:") {
					continue
				}
				file := p.Fset.File(comment.Pos())
				pos := file.PositionFor(comment.Pos(), false)
				if source == nil {
					var err error
					source, err = p.ReadFile(file.Name())
					if err != nil {
						return nil, fmt.Errorf("%s: read directive: %w", pos, err)
					}
				}
				start := file.Offset(file.LineStart(pos.Line))
				if pos.Offset > len(source) || len(bytes.TrimSpace(source[start:pos.Offset])) != 0 {
					return nil, fmt.Errorf("%s: testolint directive must be on its own line", pos)
				}
				fields := strings.Fields(comment.Text)
				if fields[0] != "//testolint:skip" || len(fields) > 2 {
					return nil, fmt.Errorf("%s: expected //testolint:skip [ID]", pos)
				}
				var id registry.ID
				if len(fields) == 2 {
					id = registry.ID(fields[1])
					if _, ok := registry.Lookup(id); !ok {
						return nil, fmt.Errorf("%s: unknown testolint rule %q", pos, id)
					}
				}
				if ignored == nil {
					ignored = map[suppression]bool{}
				}
				ignored[suppression{file, pos.Line + 1, id}] = true
			}
		}
	}
	return ignored, nil
}
