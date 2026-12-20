package analyzer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"

	"github.com/nashabanov/testolint/internal/calls"
	"github.com/nashabanov/testolint/internal/discovery"
	"github.com/nashabanov/testolint/internal/execution"
	"github.com/nashabanov/testolint/internal/registry"
	"github.com/nashabanov/testolint/internal/rules"
)

// BenchmarkAnalyzer measures the complete default analyzer on preloaded packages.
// Source generation, loading, type checking and validation are outside the timer.
func BenchmarkAnalyzer(b *testing.B) {
	for _, scenario := range []string{"NoTesto", "Valid", "Diagnostics", "Complex"} {
		for _, size := range []int{1, 10, 100} {
			b.Run(fmt.Sprintf("%s/%d", scenario, size), func(b *testing.B) {
				b.StopTimer()
				pass := benchmarkPass(b, benchmarkSource(scenario, size))
				count := 0
				pass.Report = func(analysis.Diagnostic) { count++ }
				if _, err := Analyzer.Run(pass); err != nil {
					b.Fatal(err)
				}
				want := 0
				if scenario == "Diagnostics" {
					want = size
				}
				if count != want {
					b.Fatalf("diagnostics = %d, want %d", count, want)
				}
				count = 0
				b.ReportAllocs()
				b.ResetTimer()
				b.StartTimer()
				for i := 0; i < b.N; i++ {
					if _, err := Analyzer.Run(pass); err != nil {
						b.Fatal(err)
					}
				}
				b.StopTimer()
				if count != b.N*want {
					b.Fatalf("diagnostics = %d, want %d", count, b.N*want)
				}
			})
		}
	}
}

func benchmarkPass(b *testing.B, source string) *analysis.Pass {
	b.Helper()
	dir := b.TempDir()
	stub, err := filepath.Abs("testdata/src/github.com/ozontech/testo")
	if err != nil {
		b.Fatal(err)
	}
	module := fmt.Sprintf("module benchmarkfixture\n\ngo 1.27.1\n\nrequire github.com/ozontech/testo v0.0.0\nreplace github.com/ozontech/testo => %q\n", stub)
	if strings.Contains(source, "github.com/ozontech/testo-allure") {
		allure, err := filepath.Abs("testdata/src/github.com/ozontech/testo-allure")
		if err != nil {
			b.Fatal(err)
		}
		module += fmt.Sprintf("require github.com/ozontech/testo-allure v0.0.0\nreplace github.com/ozontech/testo-allure => %q\n", allure)
	}
	for name, content := range map[string]string{"go.mod": module, "suite.go": source} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			b.Fatal(err)
		}
	}
	pkgs, err := packages.Load(&packages.Config{Dir: dir, Mode: packages.LoadAllSyntax}, ".")
	if err != nil {
		b.Fatal(err)
	}
	if packages.PrintErrors(pkgs) != 0 {
		b.Fatal("benchmark fixture failed to load")
	}
	if len(pkgs) != 1 {
		b.Fatalf("loaded %d packages, want 1", len(pkgs))
	}
	pkg := pkgs[0]
	return &analysis.Pass{Analyzer: Analyzer, Fset: pkg.Fset, Files: pkg.Syntax,
		Pkg: pkg.Types, TypesInfo: pkg.TypesInfo, TypesSizes: pkg.TypesSizes}
}

func benchmarkSource(scenario string, size int) string {
	var src strings.Builder
	src.WriteString("package benchmarkfixture\n")
	if scenario != "NoTesto" {
		src.WriteString("import \"github.com/ozontech/testo\"\ntype T = *testo.T\n")
	}
	for i := 0; i < size; i++ {
		switch scenario {
		case "NoTesto":
			fmt.Fprintf(&src, "type Plain%d struct { Value int }\nfunc (s *Plain%d) TestValue(v int) int { return s.Value + v }\n", i, i)
		case "Valid":
			fmt.Fprintf(&src, "type Suite%d struct { testo.Suite[T] }\nfunc (s *Suite%d) TestValue(t T) {}\n", i, i)
		case "Diagnostics":
			fmt.Fprintf(&src, "type Suite%d struct { testo.Suite[T] }\nfunc (s *Suite%d) TestValue() {}\n", i, i)
		case "Complex":
			fmt.Fprintf(&src, `
type Methods%d struct{}
func (*Methods%d) TestValue(t T, p struct { Value int }) {}
func (*Methods%d) CasesValue() []int { return []int{1, 2, 3} }
type Base%d struct { testo.Suite[T]; Methods%d }
type Suite%d struct { *Base%d }
func (*Suite%d) BeforeEach(t T) {}
`, i, i, i, i, i, i, i, i)
		}
	}
	return src.String()
}

// BenchmarkPipelineSelections compares shared prerequisite costs across selections.
func BenchmarkPipelineSelections(b *testing.B) {
	pass := benchmarkPass(b, benchmarkSource("Complex", 100))
	pass.Report = func(analysis.Diagnostic) {}
	for _, tc := range []struct {
		name   string
		config Config
	}{
		{"Defaults", Config{}},
		{"None", Config{DisableAll: true}},
		{"Sleep", Config{DisableAll: true, Enable: []string{"TESTO027"}}},
		{"Style", Config{DisableAll: true, Enable: []string{"TESTO025", "TESTO026"}}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			selected, err := registry.Select(tc.config.DisableAll, tc.config.Enable, tc.config.Disable)
			style := tc.config.Style.internal()
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := execution.Run(pass, rules.Build(selected, style)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPipelinePrerequisites(b *testing.B) {
	pass := benchmarkPass(b, benchmarkSource("Complex", 100))
	ctx := execution.NewContext(pass)
	facts := ctx.CallFacts()
	for _, tc := range []struct {
		name string
		run  func()
	}{
		{"Suites", func() { discovery.Suites(pass) }},
		{"Calls", func() { calls.Collect(pass) }},
		{"Runs", func() { discovery.Runs(pass, facts, ctx.Suites) }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				tc.run()
			}
		})
	}
}

// BenchmarkStructureSharedHelper excludes loading and type checking. Every test
// calls the same helper, making repeated helper analysis visible in scaling.
func BenchmarkStructureSharedHelper(b *testing.B) {
	for _, graph := range []struct {
		name string
		size int
		body string
	}{
		{"shared", 1, "leaf(t)"}, {"shared", 10, "leaf(t)"}, {"shared", 100, "leaf(t)"},
		{"chain", 1, "middle(t)"}, {"cycle", 1, "middle(t); helper(t)"},
	} {
		size := graph.size
		for _, enabled := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/tests=%d/enabled=%t", graph.name, size, enabled), func(b *testing.B) {
				b.StopTimer()
				source := `package benchmarkfixture
import (
 "github.com/ozontech/testo"
 a "github.com/ozontech/testo-allure"
)
type Context struct{*a.PluginAllure}
type T = *Context
type Suite struct{testo.Suite[T]}
func action(){}
func verify(){}
func helper(t T){` + graph.body + `}
func middle(t T){leaf(t)}
func leaf(t T){a.Step(t,"act",func(t T){action()});a.Step(t,"assert",func(t T){verify()})}
`
				for i := 0; i < size; i++ {
					source += fmt.Sprintf("func (*Suite) TestCase%d(t T){helper(t)}\n", i)
				}
				pass := benchmarkPass(b, source)
				count := 0
				pass.Report = func(analysis.Diagnostic) { count++ }
				config := Config{Style: StyleConfig{Actions: []Symbol{{Package: "benchmarkfixture", Function: "action"}}, Assertions: []Symbol{{Package: "benchmarkfixture", Function: "verify"}}}}
				if enabled {
					config.Enable = []string{"TESTO029", "TESTO030", "TESTO031"}
				}
				analyzer, err := New(config)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := analyzer.Run(pass); err != nil {
					b.Fatal(err)
				}
				if count != 0 {
					b.Fatalf("unexpected diagnostics: %d", count)
				}
				b.ReportAllocs()
				b.ResetTimer()
				b.StartTimer()
				for i := 0; i < b.N; i++ {
					if _, err := analyzer.Run(pass); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// BenchmarkSharedAnalysis varies the number of suites sharing the same
// helper while keeping the number of diagnostics constant.
func BenchmarkSharedAnalysis(b *testing.B) {
	fixture, err := os.ReadFile("testdata/src/shared_analysis/test.go")
	if err != nil {
		b.Fatal(err)
	}
	for _, size := range []int{2, 100} {
		b.Run(fmt.Sprintf("suites=%d", size), func(b *testing.B) {
			var src strings.Builder
			src.Write(fixture)
			for i := 2; i < size; i++ {
				fmt.Fprintf(&src, `
type Suite%d struct{ testo.Suite[T] }
func (*Suite%d) TestCovered(t T) {
	a.Step(t, "covered", func(t T) { shared(t) })
}
`, i, i)
			}
			pass := benchmarkPass(b, src.String())
			a := sharedAnalyzer(b, pass.Pkg.Path())
			pass.Analyzer = a
			count := 0
			pass.Report = func(analysis.Diagnostic) { count++ }
			b.ReportAllocs()
			for b.Loop() {
				if _, err := a.Run(pass); err != nil {
					b.Fatal(err)
				}
			}
			if count != 5*b.N {
				b.Fatalf("got %d diagnostics, want %d", count, 5*b.N)
			}
		})
	}
}
