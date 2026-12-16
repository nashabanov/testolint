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
	id   ruleID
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
				fields := strings.Fields(comment.Text)
				if pos.Offset > len(source) || len(bytes.TrimSpace(source[start:pos.Offset])) != 0 || fields[0] != "//testolint:ignore-next-line" || len(fields) < 3 {
					return nil, fmt.Errorf("%s: expected standalone //testolint:ignore-next-line ID reason", pos)
				}
				id := ruleID(fields[1])
				if _, ok := registry[id]; !ok {
					return nil, fmt.Errorf("%s: unknown testolint rule %q", pos, id)
				}
				if _, second := registry[ruleID(fields[2])]; second {
					return nil, fmt.Errorf("%s: expected one rule ID and a reason", pos)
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
		if file == nil || !ignored[suppression{file, file.PositionFor(d.Pos, false).Line, ruleID(d.Category)}] {
			p.Report(d)
		}
	}, nil
}
