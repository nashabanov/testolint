package golangci_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Run with TESTOLINT_GOLANGCI_BINARY pointing to a binary built by golangci-lint custom.
func TestIntegration(t *testing.T) {
	binary := os.Getenv("TESTOLINT_GOLANGCI_BINARY")
	if binary == "" {
		t.Skip("set TESTOLINT_GOLANGCI_BINARY to run the custom golangci-lint boundary test")
	}
	binary, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	// Assert every diagnostic: golangci-lint otherwise caps identical messages
	// at three, which can hide a correct fourth TESTO017 from this fixture.
	cmd := exec.Command(binary, "run", "--max-same-issues=0", "--config", ".golangci.yml", "./...")
	cmd.Dir = "testdata/integration"
	output, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("expected diagnostic exit code 1, got %v\n%s", err, output)
	}
	for _, match := range regexp.MustCompile(`(TESTO[0-9]{3}):[^\n]*`).FindAllStringSubmatch(string(output), -1) {
		url := "https://github.com/nashabanov/testolint/blob/main/docs/rules/" + match[1] + ".md"
		if strings.Count(match[0], url) != 1 || strings.Count(match[0], match[1]+":") != 1 {
			t.Errorf("invalid diagnostic link: %s", match[0])
		}
	}
	for _, diagnostic := range []struct {
		id    string
		count int
	}{
		{"TESTO001:", 1},
		{"TESTO012:", 3},
		{"TESTO013:", 2},
		{"TESTO014:", 4},
		{"TESTO015:", 3},
		{"TESTO016:", 2},
		{"TESTO017:", 5},
		{"TESTO018:", 1},
		{"TESTO019:", 2},
		{"TESTO020:", 1},
		{"TESTO021:", 1},
		{"TESTO022:", 1},
		{"TESTO024:", 1},
		{"TESTO010:", 1},
		{"TESTO023:", 1},
		{"(testolint)", 29},
	} {
		if count := strings.Count(string(output), diagnostic.id); count != diagnostic.count {
			t.Errorf("%s count=%d, want %d\n%s", diagnostic.id, count, diagnostic.count, output)
		}
	}
	for _, position := range []string{
		"plugin_parent_test.go:11:5: TESTO024:",
		"empty_make_test.go:8:23: TESTO010:",
		"provider_test.go:13:15: TESTO023:",
		"construction_test.go:11:2: TESTO021:",
		"construction_test.go:15:2: TESTO022:",
		"teardown_test.go:16:51: TESTO020:",
		"execution_test.go:9:29: TESTO019:",
		"execution_test.go:10:36: TESTO019:",
		"execution_test.go:11:23: TESTO018:",
		"coverage_test.go:14:8: TESTO014:",
		"coverage_test.go:15:2: TESTO016:",
		"coverage_test.go:28:27: TESTO015:",
		"coverage_test.go:43:2: TESTO017:",
	} {
		if !strings.Contains(string(output), position) {
			t.Errorf("missing position %q\n%s", position, output)
		}
	}
	clean := exec.Command(binary, "run", "--config", ".golangci.yml", "./clean")
	clean.Dir = "testdata/integration"
	if output, err := clean.CombinedOutput(); err != nil || strings.Contains(string(output), "TESTO") {
		t.Fatalf("clean suite: %v\n%s", err, output)
	}
}

func TestIntegrationConfiguration(t *testing.T) {
	binary := os.Getenv("TESTOLINT_GOLANGCI_BINARY")
	if binary == "" {
		t.Skip("set TESTOLINT_GOLANGCI_BINARY to run configuration boundary tests")
	}
	binary, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, settings string
		ids            []string
		errorText      string
	}{
		{name: "defaults", ids: []string{"TESTO006", "TESTO012", "TESTO018", "TESTO019", "TESTO021", "TESTO022"}},
		{name: "only callback", settings: "disable-all: true\n            enable: [TESTO019]", ids: []string{"TESTO019"}},
		{name: "policy opt in", settings: "disable-all: true\n            enable: [TESTO006]", ids: []string{"TESTO006"}},
		{name: "none", settings: "disable-all: true"},
		{name: "empty lists", settings: "enable: []\n            disable: []", ids: []string{"TESTO006", "TESTO012", "TESTO018", "TESTO019", "TESTO021", "TESTO022"}},
		{name: "only cleanup", settings: "disable: [TESTO006, TESTO012, TESTO019, TESTO021, TESTO022]", ids: []string{"TESTO018"}},
		{name: "only fields", settings: "disable-all: true\n            enable: [TESTO021]", ids: []string{"TESTO021"}},
		{name: "only cycles", settings: "disable-all: true\n            enable: [TESTO022]", ids: []string{"TESTO022"}},
		{name: "unknown ID", settings: "enable: [TESTO999]", errorText: "unknown rule"},
		{name: "conflict", settings: "enable: [TESTO019]\n            disable: [TESTO019]", errorText: "both enable and disable"},
		{name: "duplicate", settings: "enable: [TESTO019, TESTO019]", errorText: "duplicate rule"},
		{name: "wrong type", settings: "enable: TESTO019", errorText: "decoding settings"},
		{name: "unknown setting", settings: "enabel: [TESTO019]", errorText: "unknown field"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := "version: \"2\"\nlinters:\n  default: none\n  enable: [testolint]\n  settings:\n    custom:\n      testolint:\n        type: module\n"
			if tc.settings != "" {
				config += "        settings:\n            " + tc.settings + "\n"
			}
			path := filepath.Join(t.TempDir(), "config.yml")
			if err := os.WriteFile(path, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			target := "./testdata/selection"
			if tc.errorText != "" {
				target = "./does-not-exist"
			}
			cmd := exec.Command(binary, "run", "--max-same-issues=0", "--config", path, target)
			cmd.Dir = "testdata/integration"
			output, err := cmd.CombinedOutput()
			if tc.errorText != "" {
				if err == nil || !strings.Contains(string(output), tc.errorText) {
					t.Fatalf("expected %q: %v\n%s", tc.errorText, err, output)
				}
				return
			}
			if len(tc.ids) == 0 {
				if err != nil || strings.Contains(string(output), "TESTO") {
					t.Fatalf("expected no diagnostics: %v\n%s", err, output)
				}
			} else {
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 1 {
					t.Fatalf("expected diagnostic exit: %v\n%s", err, output)
				}
				if strings.Count(string(output), "(testolint)") != len(tc.ids) {
					t.Fatalf("unexpected diagnostic count\n%s", output)
				}
				for _, id := range tc.ids {
					positions := map[string]string{
						"TESTO006": "selection_test.go:12:10: ",
						"TESTO012": "selection_test.go:27:20: ",
						"TESTO018": "selection_test.go:29:23: ",
						"TESTO019": "selection_test.go:28:22: ",
						"TESTO021": "selection_test.go:16:2: ",
						"TESTO022": "selection_test.go:18:19: ",
					}
					if !strings.Contains(string(output), positions[id]+id+":") {
						t.Errorf("missing %s\n%s", id, output)
					}
				}
			}
			clean := exec.Command(binary, "run", "--config", path, "./clean")
			clean.Dir = cmd.Dir
			if output, err := clean.CombinedOutput(); err != nil {
				t.Fatalf("clean: %v\n%s", err, output)
			}
		})
	}
}

// Check style diagnostics and fixes against the actual Allure plugin, not stubs.
func TestIntegrationStyle(t *testing.T) {
	binary := os.Getenv("TESTOLINT_GOLANGCI_BINARY")
	if binary == "" {
		t.Skip("set TESTOLINT_GOLANGCI_BINARY to run real-Allure style checks")
	}
	binary, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/integration")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, enable  string
		header, steps int
	}{
		{"default", "", 0, 0},
		{"header", "TESTO025", 1, 0},
		{"steps", "TESTO026", 0, 2},
		{"both", "TESTO025, TESTO026", 1, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := "version: \"2\"\nlinters:\n  default: none\n  enable: [testolint]\n  settings:\n    custom:\n      testolint:\n        type: module\n"
			if tc.enable != "" {
				config += "        settings:\n          enable: [" + tc.enable + "]\n"
			}
			configPath := filepath.Join(t.TempDir(), "config.yml")
			if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			run := func(fix bool) (string, error) {
				args := []string{"run", "--max-same-issues=0", "--config", configPath}
				if fix {
					args = append(args, "--fix")
				}
				args = append(args, ".")
				cmd := exec.Command(binary, args...)
				cmd.Dir = filepath.Join(dir, "testdata", "style")
				out, err := cmd.CombinedOutput()
				return string(out), err
			}
			output, err := run(false)
			if tc.header+tc.steps == 0 {
				if err != nil {
					t.Fatalf("default style: %v\n%s", err, output)
				}
			} else {
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 1 {
					t.Fatalf("expected diagnostics: %v\n%s", err, output)
				}
			}
			if strings.Count(output, "TESTO025:") != tc.header || strings.Count(output, "TESTO026:") != tc.steps || strings.Count(output, "(testolint)") != tc.header+tc.steps {
				t.Fatalf("unexpected diagnostics:\n%s", output)
			}
			if tc.name == "both" {
				if out, err := run(true); err != nil {
					t.Fatalf("fix: %v\n%s", err, out)
				}
				if out, err := run(false); err != nil || strings.Contains(out, "TESTO") {
					t.Fatalf("after fix: %v\n%s", err, out)
				}
				source := filepath.Join(dir, "testdata", "style", "suite_test.go")
				before, err := os.ReadFile(source)
				if err != nil {
					t.Fatal(err)
				}
				if out, err := run(true); err != nil {
					t.Fatalf("second fix: %v\n%s", err, out)
				}
				after, err := os.ReadFile(source)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(before, after) {
					t.Fatal("second fix changed source")
				}
				verify := exec.Command("go", "test", "./...", "-count=1")
				verify.Dir = filepath.Dir(source)
				if out, err := verify.CombinedOutput(); err != nil {
					t.Fatalf("fixed runtime fixture: %v\n%s", err, out)
				}

			}
		})
	}
}

func TestIntegrationSleep(t *testing.T) {
	binary := os.Getenv("TESTOLINT_GOLANGCI_BINARY")
	if binary == "" {
		t.Skip("set TESTOLINT_GOLANGCI_BINARY")
	}
	binary, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	for _, disabled := range []bool{false, true} {
		config := "version: \"2\"\nlinters:\n  default: none\n  enable: [testolint]\n  settings:\n    custom:\n      testolint:\n        type: module\n"
		if disabled {
			config += "        settings:\n          disable: [TESTO027]\n"
		}
		path := filepath.Join(t.TempDir(), "config.yml")
		if err := os.WriteFile(path, []byte(config), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "run", "--config", path, "./testdata/sleep")
		cmd.Dir = "testdata/integration"
		out, err := cmd.CombinedOutput()
		if disabled {
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || strings.Count(string(out), "TESTO007:") != 1 || strings.Contains(string(out), "TESTO027:") {
				t.Fatalf("disabled: %v\n%s", err, out)
			}
			continue
		}
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 || strings.Count(string(out), "TESTO007:") != 1 || strings.Count(string(out), "TESTO027:") != 1 || strings.Count(string(out), "(https://github.com/nashabanov/testolint/blob/main/docs/rules/TESTO027.md)") != 1 {
			t.Fatalf("default: %v\n%s", err, out)
		}
	}
}

func TestIntegrationStructure(t *testing.T) {
	binary := os.Getenv("TESTOLINT_GOLANGCI_BINARY")
	if binary == "" {
		t.Skip("set TESTOLINT_GOLANGCI_BINARY to verify the external plugin")
	}
	binary, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, target, settings, id string
		count                      int
	}{
		{"strict", "./phases", "phases: {strict: true}", "TESTO030", 4},
		{"relaxed", "./phases", "phases: {strict: false}", "TESTO030", 1},
		{"assertions", "./assertions", "phases: {strict: true}", "TESTO031", 4},
		{"actions", "./phases", "phases: {strict: true}", "TESTO029", 4},
		{"helper-header", "./helpers", "header: {required: [[Title]]}", "TESTO028", 1},
		{"helper-action", "./helpers", "phases: {}", "TESTO029", 1},
		{"helper-assert", "./helpers", "phases: {}", "TESTO031", 1},
		{"helper-fatal", "./helpers", "phases: {}", "TESTO032", 1},
		{"header", "./header", "header: {required: [[Title, Titlef]]}", "TESTO028", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := `version: "2"
linters:
  default: none
  enable: [testolint]
  settings:
    custom:
      testolint:
        type: module
        settings:
          disable-all: true
          enable: [` + tc.id + `]
          style:
            ` + tc.settings + `
            actions:
              - {package: testolint-style-integration/phases, function: action}
              - {package: testolint-style-integration/helpers, function: action}
            assertions:
              - {package: testolint-style-integration/phases, function: verify}
`
			path := filepath.Join(t.TempDir(), "config.yml")
			if err := os.WriteFile(path, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "run", "--max-same-issues=0", "--config", path, tc.target)
			cmd.Dir = "testdata/integration/testdata/style"
			out, err := cmd.CombinedOutput()
			exit, ok := errors.AsType[*exec.ExitError](err)
			if !ok || exit.ExitCode() != 1 || strings.Count(string(out), tc.id+":") != tc.count {
				t.Fatalf("%v: %s", err, out)
			}
		})
	}
}

func TestIntegrationOperationPatterns(t *testing.T) {
	binary := os.Getenv("TESTOLINT_GOLANGCI_BINARY")
	if binary == "" {
		t.Skip("set TESTOLINT_GOLANGCI_BINARY to verify the external plugin")
	}
	binary, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, style string
		conflict    bool
	}{
		{"ignore", `{"phases":{"strict":true},"actions":[{"package":"testolint-style-integration/operation_ignore","function":"action"},{"package":"testolint-style-integration/operation_ignore/remote/...","function":"*"}],"assertions":[{"package":"testolint-style-integration/operation_ignore","function":"verify"}],"ignore":[{"package":"testolint-style-integration/operation_ignore","function":"ignored"},{"package":"testolint-style-integration/operation_ignore/remote","function":"Ignored"}]}`, false},
		{"narrow-wide", `{"actions":[{"package":"testolint-style-integration/operation_ignore/...","function":"*"}],"assertions":[{"package":"testolint-style-integration/...","function":"*"}]}`, true},
		{"wide-narrow", `{"actions":[{"package":"testolint-style-integration/...","function":"*"}],"assertions":[{"package":"testolint-style-integration/operation_ignore/...","function":"*"}]}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := `version: "2"
linters:
  default: none
  enable: [testolint]
  settings:
    custom:
      testolint:
        type: module
        settings:
          disable-all: true
          enable: [TESTO029, TESTO030, TESTO031]
          style: ` + tc.style + "\n"
			path := filepath.Join(t.TempDir(), "config.yml")
			if err := os.WriteFile(path, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "run", "--max-same-issues=0", "--config", path, "./operation_ignore/...")
			cmd.Dir = "testdata/integration/testdata/style"
			out, err := cmd.CombinedOutput()
			if tc.conflict {
				if err == nil || !strings.Contains(string(out), "conflicting operation patterns") {
					t.Fatalf("%v: %s", err, out)
				}
				return
			}
			exit, ok := errors.AsType[*exec.ExitError](err)
			if !ok || exit.ExitCode() != 1 || strings.Count(string(out), "TESTO029:") != 3 || strings.Count(string(out), "TESTO030:") != 1 || strings.Contains(string(out), "TESTO031:") {
				t.Fatalf("%v: %s", err, out)
			}
		})
	}
}

func TestIntegrationFatal(t *testing.T) {
	binary := os.Getenv("TESTOLINT_GOLANGCI_BINARY")
	if binary == "" {
		t.Skip("set TESTOLINT_GOLANGCI_BINARY")
	}
	for _, setting := range []string{"{}", "{disable: [TESTO032]}", "{enable: [TESTO032]}"} {
		config := `version: "2"
linters:
  default: none
  enable: [testolint]
  settings:
    custom:
      testolint:
        type: module
        settings: ` + setting + "\n"
		path := filepath.Join(t.TempDir(), "config.yml")
		if err := os.WriteFile(path, []byte(config), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "run", "--config", path, "./testdata/fatal")
		cmd.Dir = "testdata/integration"
		out, err := cmd.CombinedOutput()
		if strings.Contains(setting, "enable") {
			exit, ok := errors.AsType[*exec.ExitError](err)
			if !ok || exit.ExitCode() != 1 || strings.Count(string(out), "TESTO032:") != 1 {
				t.Fatalf("%s: %v %s", setting, err, out)
			}
		} else if err != nil || strings.Contains(string(out), "TESTO032:") {
			t.Fatalf("%s: %v %s", setting, err, out)
		}
	}
}

func TestIntegrationDirectives(t *testing.T) {
	// Rebuilding a local plugin can retain the same custom driver version.
	t.Setenv("GOLANGCI_LINT_CACHE", t.TempDir())
	binary := os.Getenv("TESTOLINT_GOLANGCI_BINARY")
	if binary == "" {
		t.Skip("set TESTOLINT_GOLANGCI_BINARY")
	}
	path := filepath.Join(t.TempDir(), "config.yml")
	config := `version: "2"
linters:
  default: none
  enable: [testolint]
  settings:
    custom:
      testolint:
        type: module
`
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"badid", "legacy", "badskip"} {
		cmd := exec.Command(binary, "run", "--config", path, "./testdata/"+target)
		cmd.Dir = "testdata/integration"
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), "input.go:3:1") {
			t.Errorf("%s: %v %s", target, err, out)
		}
	}
}
