package analyzer

import (
	"bytes"
	"fmt"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type suppression struct {
	file *token.File
	line int
	id   ruleID // Empty matches every rule.
}

func directiveReporter(p *analysis.Pass) (func(analysis.Diagnostic), error) {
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
				var id ruleID
				if len(fields) == 2 {
					id = ruleID(fields[1])
					if _, ok := registry[id]; !ok {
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
	if len(ignored) == 0 {
		return p.Report, nil
	}
	return func(d analysis.Diagnostic) {
		file := p.Fset.File(d.Pos)
		if file != nil {
			line := file.PositionFor(d.Pos, false).Line
			if ignored[suppression{file, line, ""}] || ignored[suppression{file, line, ruleID(d.Category)}] {
				return
			}
		}
		p.Report(d)
	}, nil
}
