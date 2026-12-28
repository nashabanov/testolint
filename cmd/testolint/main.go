package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/nashabanov/testolint/analyzer"
	"golang.org/x/tools/go/analysis/singlechecker"
)

// Release builds set version with -ldflags. go install records the module version.
var version string

func main() {
	flag.BoolFunc("version", "print the testolint version and exit", func(string) error {
		if info, ok := debug.ReadBuildInfo(); version == "" && ok {
			version = info.Main.Version
		}
		if version == "" {
			version = "(devel)"
		}
		fmt.Println("testolint", version)
		os.Exit(0)
		return nil
	})
	a, err := analyzer.New(analyzer.Config{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	singlechecker.Main(a)
}
