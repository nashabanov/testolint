package analyzer

import (
	"golang.org/x/tools/go/analysis"

	"github.com/nashabanov/testolint/internal/execution"
)

var Analyzer = &analysis.Analyzer{
	Name: "testolint",
	Doc:  "check testo usage",
	Run:  run,
}

func run(p *analysis.Pass) (any, error) {
	return runConfig(p, Config{})
}

func runConfig(p *analysis.Pass, config Config) (any, error) {
	checks, err := resolveConfig(config)
	if err != nil {
		return nil, err
	}
	return execution.Run(p, checks)
}
