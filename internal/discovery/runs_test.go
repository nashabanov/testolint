package discovery

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/model"
)

func TestDiscoverRunsMissingTypeInfo(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "runs.go", `package p
 func f() { run := testo.RunSuite[S]; run(t, s); testo.RunSubSuite(t, s) }
 `, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, info := range []*types.Info{nil, {}} {
		p := &analysis.Pass{Fset: fset, Files: []*ast.File{file}, TypesInfo: info}
		got := Runs(p, calls.Collect(p), func() []*model.Suite {
			t.Fatal("unexpected suite discovery without type information")
			return nil
		})
		if len(got) != 0 {
			t.Fatalf("unexpected runs without type information: %v", got)
		}
	}
}
