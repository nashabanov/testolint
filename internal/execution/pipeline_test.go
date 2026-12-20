package execution

import (
	"go/token"
	"go/types"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/model"
)

func TestEmptyPipeline(t *testing.T) {
	// An empty selection needs neither package data nor a reporter.
	result, err := Run(nil, RuleSet{})
	if result != nil || err != nil {
		t.Fatalf("empty pipeline = (%v, %v), want (nil, nil)", result, err)
	}
}

func TestRunContext(t *testing.T) {
	pkg := types.NewPackage(model.TestoImportPath, "testo")
	name := types.NewTypeName(token.NoPos, pkg, "T", nil)
	testType := types.NewPointer(types.NewNamed(name, types.NewStruct(nil, nil), nil))
	build := defaultBuilders()
	build.Suites = func(*analysis.Pass) []*model.Suite {
		return []*model.Suite{{TType: testType}}
	}
	build.Runs = func(_ *analysis.Pass, _ *calls.Facts, suites func() []*model.Suite) []*model.Run {
		return []*model.Run{{Suite: suites()[0]}}
	}

	var current, previous *Context
	var order []string
	observe := func(ctx *Context, group string) {
		if ctx != current {
			t.Errorf("%s received a different context", group)
		}
		order = append(order, group)
	}
	rules := RuleSet{
		Suites: []SuiteCheck{SuiteFactory(func() SuiteRule {
			var called bool
			return func(ctx *Context, _ *model.Suite) {
				if called {
					t.Error("suite checker reused across runs")
				}
				called = true
				current = ctx
				observe(ctx, "suite")
			}
		})},
		Parallel:      []ParallelRule{func(ctx *Context, _ *ParallelModel) { observe(ctx, "parallel") }},
		AfterParallel: []SuiteRule{func(ctx *Context, _ *model.Suite) { observe(ctx, "after") }},
		Runs: []RunRule{func(ctx *Context, run *model.Run) {
			observe(ctx, "run")
			if run.Suite != ctx.Suites()[0] {
				t.Error("run and suite checks used different models")
			}
		}},
		Packages: []PackageRule{func(ctx *Context) { observe(ctx, "package") }},
	}
	pass := &analysis.Pass{}
	for range 2 {
		order = nil
		if _, err := build.Run(pass, rules); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(order, []string{"suite", "parallel", "after", "run", "package"}) {
			t.Fatalf("unexpected execution order: %v", order)
		}
		if previous == current || pass.Report != nil {
			t.Fatal("context or reporter leaked between runs")
		}
		previous = current
	}
}
