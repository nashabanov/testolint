package reporting

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestDirectivePositions(t *testing.T) {
	for _, tc := range []struct {
		line    string
		invalid bool
	}{
		{"//testolint:skip", false},
		{"//testolint:skip TESTO027", false},
		{"//testolint:skip TESTO999", true},
		{"//testolint:skip TESTO027 TESTO028", true},
		{"//testolint:skip *", true},
		{"var x int //testolint:skip", true},
		{"//testolint:skip TESTO027 polling", true},
		{"//testolint:skip TESTO027,TESTO028", true},
		{"//testolint:ignore-next-line TESTO027 polling", true},
		{"//testolint:ignore-file TESTO027 why", true},
	} {
		t.Run(tc.line, func(t *testing.T) {
			source := []byte("package p\n//line generated.go:500\n" + tc.line + "\nvar y int\n//line generated.go:501\nvar z int\n")
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "input.go", source, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			var got []token.Pos
			p := &analysis.Pass{Fset: fs, Files: []*ast.File{file}, ReadFile: func(string) ([]byte, error) { return source, nil }, Report: func(d analysis.Diagnostic) { got = append(got, d.Pos) }}
			reporter, err := New(p, nil)
			if (err != nil) != tc.invalid {
				t.Fatalf("error = %v", err)
			}
			if err != nil {
				return
			}
			for _, d := range file.Decls {
				reporter.Report(analysis.Diagnostic{Pos: d.Pos(), Category: "TESTO027"})
			}
			if len(got) != 1 || got[0] != file.Decls[1].Pos() {
				t.Fatalf("reported %v", got)
			}
		})
	}
}
