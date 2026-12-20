package analyzer

import "golang.org/x/tools/go/analysis"

var Analyzer = &analysis.Analyzer{
	Name: "testolint",
	Doc:  "check testo usage",
	Run:  run,
}

func run(p *analysis.Pass) (any, error) {
	selected, err := resolveConfig(Config{})
	if err != nil {
		return nil, err
	}
	return runSelected(p, selected)
}
